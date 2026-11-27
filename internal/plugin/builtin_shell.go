package plugin

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"cronicle-go/internal/model"
	"cronicle-go/internal/monitor"
)

func runBuiltinShell(ctx context.Context, job *model.Job, extraEnv map[string]string, lw *LogWriter, cb RunCallbacks) (int, string) {
	script := ParamString(job.Params, "script", "")
	if strings.TrimSpace(script) == "" {
		return 1, "Shell script source is empty"
	}
	interpreter := strings.ToLower(strings.TrimSpace(ParamString(job.Params, "interpreter", "auto")))
	annotate := ParamBool(job.Params, "annotate")
	interpretJSON := ParamBool(job.Params, "json")

	tmpFile, cmd, err := buildShellCommand(ctx, job.ID, script, interpreter)
	if err != nil {
		return 1, fmt.Sprintf("Failed to prepare shell script: %v", err)
	}
	defer os.Remove(tmpFile)

	if job.Cwd != "" {
		cmd.Dir = job.Cwd
	}
	cmd.Env = BuildJobEnv(job, extraEnv)
	monitor.ConfigureCmdForGroup(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return 1, fmt.Sprintf("Failed to attach stdout: %v", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return 1, fmt.Sprintf("Failed to attach stderr: %v", err)
	}

	if err := cmd.Start(); err != nil {
		return 1, fmt.Sprintf("Script failed to start: %v", err)
	}
	if cb.OnPID != nil && cmd.Process != nil {
		cb.OnPID(cmd.Process.Pid)
	}

	var stderrBuf strings.Builder
	var stderrMu sync.Mutex
	var sentHTML bool
	var wg sync.WaitGroup
	wg.Add(2)

	// 读取 stdout
	go func() {
		defer wg.Done()
		reader := bufio.NewReaderSize(stdout, 64*1024)
		for {
			rawLine, rerr := reader.ReadBytes('\n')
			if len(rawLine) > 0 {
				line := DecodeToUTF8(rawLine)
				if interpretJSON {
					if msg, ok := tryParseJSONLine(line); ok {
						if msg.HTML != nil {
							sentHTML = true
						}
						if cb.OnUpdate != nil {
							cb.OnUpdate(msg)
						}
						goto nextLine
					}
				}
				if prog, ok := ParseProgressLine(line); ok {
					if cb.OnUpdate != nil {
						cb.OnUpdate(UpdateMessage{Progress: &prog})
					}
				} else {
					if annotate {
						line = formatLogLineWithTimestamp(line)
					}
					lw.WriteString(line)
				}
			}
		nextLine:
			if rerr != nil {
				if !errors.Is(rerr, io.EOF) {
					lw.WriteString(fmt.Sprintf("[stdout error] %v\n", rerr))
				}
				break
			}
		}
	}()

	// 读取 stderr
	go func() {
		defer wg.Done()
		reader := bufio.NewReaderSize(stderr, 32*1024)
		for {
			rawLine, rerr := reader.ReadBytes('\n')
			if len(rawLine) > 0 {
				line := DecodeToUTF8(rawLine)
				stderrMu.Lock()
				if stderrBuf.Len() < 32768 {
					stderrBuf.WriteString(line)
				} else if !strings.HasSuffix(stderrBuf.String(), "...") {
					stderrBuf.WriteString("...")
				}
				stderrMu.Unlock()

				if annotate {
					line = formatLogLineWithTimestamp(line)
				}
				lw.WriteString(line)
			}
			if rerr != nil {
				break
			}
		}
	}()

	wg.Wait()
	waitErr := cmd.Wait()

	exitCode := 0
	desc := ""
	if waitErr != nil {
		exitCode = 1
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) && exitErr.ExitCode() != 0 {
			exitCode = exitErr.ExitCode()
		}
		desc = fmt.Sprintf("Script exited with code: %d", exitCode)
	}

	stderrText := StripANSI(stderrBuf.String())
	if strings.TrimSpace(stderrText) != "" {
		if !sentHTML && cb.OnUpdate != nil {
			if rep := makeErrorHTMLReport(stderrText); rep != nil {
				cb.OnUpdate(UpdateMessage{HTML: rep})
			}
		}
		if exitCode != 0 {
			firstLine := strings.TrimSpace(strings.SplitN(strings.TrimSpace(stderrText), "\n", 2)[0])
			if firstLine != "" && len(firstLine) < 256 {
				desc += ": " + firstLine
			}
		}
	}

	return exitCode, desc
}

func buildShellCommand(ctx context.Context, jobID, script, interpreter string) (string, *exec.Cmd, error) {
	tmpDir := os.TempDir()
	hasShebang := strings.HasPrefix(strings.TrimSpace(script), "#!")

	if interpreter == "" || interpreter == "auto" {
		if runtime.GOOS == "windows" {
			if hasShebang {
				firstLine := strings.SplitN(strings.TrimSpace(script), "\n", 2)[0]
				if strings.Contains(firstLine, "bash") {
					interpreter = "bash"
				} else if strings.Contains(firstLine, "sh") {
					interpreter = "sh"
				} else {
					interpreter = "cmd"
				}
			} else {
				interpreter = "cmd"
			}
		} else {
			interpreter = "sh"
		}
	}

	switch interpreter {
	case "cmd":
		tmpPath := filepath.Join(tmpDir, fmt.Sprintf("cronicle-script-%s.bat", jobID))
		// 注入 UTF-8 代码页切换防止中文乱码
		normalized := strings.ReplaceAll(script, "\r\n", "\n")
		normalized = strings.ReplaceAll(normalized, "\n", "\r\n")
		content := "@echo off\r\nchcp 65001 >nul\r\n" + normalized + "\r\n"
		if err := os.WriteFile(tmpPath, []byte(content), 0700); err != nil {
			return "", nil, err
		}
		cmd := exec.CommandContext(ctx, "cmd.exe", "/C", tmpPath)
		return tmpPath, cmd, nil

	case "powershell":
		tmpPath := filepath.Join(tmpDir, fmt.Sprintf("cronicle-script-%s.ps1", jobID))
		prefix := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8\r\n$OutputEncoding = [System.Text.Encoding]::UTF8\r\n"
		if err := os.WriteFile(tmpPath, []byte(prefix+script+"\r\n"), 0700); err != nil {
			return "", nil, err
		}
		psBin := "powershell"
		if _, err := exec.LookPath("pwsh"); err == nil && runtime.GOOS != "windows" {
			psBin = "pwsh"
		}
		cmd := exec.CommandContext(ctx, psBin, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", tmpPath)
		return tmpPath, cmd, nil

	case "bash":
		tmpPath := filepath.Join(tmpDir, fmt.Sprintf("cronicle-script-%s.sh", jobID))
		normalized := strings.ReplaceAll(script, "\r\n", "\n")
		if err := os.WriteFile(tmpPath, []byte(normalized+"\n"), 0755); err != nil {
			return "", nil, err
		}
		cmd := exec.CommandContext(ctx, "bash", tmpPath)
		return tmpPath, cmd, nil

	default: // "sh"
		tmpPath := filepath.Join(tmpDir, fmt.Sprintf("cronicle-script-%s.sh", jobID))
		normalized := strings.ReplaceAll(script, "\r\n", "\n")
		if err := os.WriteFile(tmpPath, []byte(normalized+"\n"), 0755); err != nil {
			return "", nil, err
		}
		if hasShebang && runtime.GOOS != "windows" {
			cmd := exec.CommandContext(ctx, tmpPath)
			return tmpPath, cmd, nil
		}
		cmd := exec.CommandContext(ctx, "/bin/sh", tmpPath)
		return tmpPath, cmd, nil
	}
}
