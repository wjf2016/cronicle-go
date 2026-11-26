package plugin

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"

	"cronicle-go/internal/model"
	"cronicle-go/internal/monitor"
)

func runExternalPlugin(ctx context.Context, job *model.Job, extraEnv map[string]string, lw *LogWriter, cb RunCallbacks) (int, string) {
	parts, err := splitCommandArgs(job.Command)
	if err != nil || len(parts) == 0 {
		return 1, fmt.Sprintf("Invalid plugin command %q: %v", job.Command, err)
	}

	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)
	if job.Cwd != "" {
		cmd.Dir = job.Cwd
	}
	cmd.Env = BuildJobEnv(job, extraEnv)
	monitor.ConfigureCmdForGroup(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return 1, fmt.Sprintf("Failed to attach stdin: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return 1, fmt.Sprintf("Failed to attach stdout: %v", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return 1, fmt.Sprintf("Failed to attach stderr: %v", err)
	}

	if err := cmd.Start(); err != nil {
		return 1, fmt.Sprintf("Failed to start plugin %q: %v", job.Command, err)
	}
	if cb.OnPID != nil && cmd.Process != nil {
		cb.OnPID(cmd.Process.Pid)
	}

	// 通过 stdin 传入完整 Job JSON（对齐原版 pixl-json-stream 协议）
	go func() {
		defer stdin.Close()
		payload, merr := json.Marshal(job)
		if merr == nil {
			_, _ = stdin.Write(append(payload, '\n'))
		}
	}()

	var lastCode *int
	var lastDesc *string
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		reader := bufio.NewReaderSize(stdout, 64*1024)
		for {
			rawLine, rerr := reader.ReadBytes('\n')
			if len(rawLine) > 0 {
				line := DecodeToUTF8(rawLine)
				if msg, ok := tryParseJSONLine(line); ok {
					if msg.Code != nil {
						c := *msg.Code
						lastCode = &c
					}
					if msg.Description != nil {
						d := *msg.Description
						lastDesc = &d
					}
					if cb.OnUpdate != nil {
						cb.OnUpdate(msg)
					}
				} else {
					lw.WriteString(line)
				}
			}
			if rerr != nil {
				if !errors.Is(rerr, io.EOF) {
					lw.WriteString(fmt.Sprintf("[stdout error] %v\n", rerr))
				}
				break
			}
		}
	}()

	go func() {
		defer wg.Done()
		reader := bufio.NewReaderSize(stderr, 32*1024)
		for {
			rawLine, rerr := reader.ReadBytes('\n')
			if len(rawLine) > 0 {
				lw.WriteRaw(rawLine)
			}
			if rerr != nil {
				break
			}
		}
	}()

	wg.Wait()
	waitErr := cmd.Wait()

	if lastCode != nil {
		desc := ""
		if lastDesc != nil {
			desc = *lastDesc
		}
		return *lastCode, desc
	}

	if waitErr != nil {
		code := 1
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) && exitErr.ExitCode() != 0 {
			code = exitErr.ExitCode()
		}
		return code, fmt.Sprintf("Plugin exited with code %d: %v", code, waitErr)
	}
	return 0, ""
}

// splitCommandArgs 解析命令行参数（支持单双引号），并拒绝管道/重定向元字符
func splitCommandArgs(command string) ([]string, error) {
	var args []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	escaped := false

	for _, r := range command {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' && !inSingle {
			// Windows 路径允许反斜杠，仅当紧跟引号时视作转义或保留
			cur.WriteRune(r)
			continue
		}
		if r == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if r == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if !inSingle && !inDouble {
			if r == '|' || r == '>' || r == '<' || r == ';' || r == '&' {
				return nil, errors.New("command cannot contain shell redirects or pipes")
			}
			if r == ' ' || r == '\t' {
				if cur.Len() > 0 {
					args = append(args, cur.String())
					cur.Reset()
				}
				continue
			}
		}
		cur.WriteRune(r)
	}
	if inSingle || inDouble {
		return nil, errors.New("unclosed quote in command")
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args, nil
}
