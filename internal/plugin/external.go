package plugin

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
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

func runExternalPlugin(ctx context.Context, job *model.Job, extraEnv map[string]string, lw *LogWriter, cb RunCallbacks) (int, string) {
	parts, err := splitCommandArgs(job.Command)
	if err != nil || len(parts) == 0 {
		return 1, fmt.Sprintf("Invalid plugin command %q: %v", job.Command, err)
	}
	parts = resolveExternalCommand(strings.TrimSpace(job.Command), parts, job.Cwd)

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
						d := StripANSI(*msg.Description)
						msg.Description = &d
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

// resolveExternalCommand 兼容直接填写脚本路径（含 Shebang 或常见脚本扩展名）的插件命令，尤其是 Windows 无法直接 CreateProcess 执行脚本的场景
func resolveExternalCommand(rawCommand string, parts []string, cwd string) []string {
	if len(parts) == 0 {
		return parts
	}

	scriptArg := parts[0]
	restArgs := parts[1:]
	resolvedPath, info := findExistingFile(scriptArg, cwd)
	// 若命令行未加引号且路径含空格，兜底判断完整命令是否直接指向一个脚本文件
	if resolvedPath == "" && rawCommand != "" && len(parts) > 1 {
		if fullPath, fullInfo := findExistingFile(rawCommand, cwd); fullPath != "" {
			scriptArg = rawCommand
			restArgs = nil
			resolvedPath = fullPath
			info = fullInfo
		}
	}
	if resolvedPath == "" || info == nil {
		return parts
	}

	ext := strings.ToLower(filepath.Ext(resolvedPath))
	if runtime.GOOS == "windows" {
		switch ext {
		case ".exe", ".com":
			return append([]string{scriptArg}, restArgs...)
		case ".bat", ".cmd":
			return append([]string{"cmd", "/c", scriptArg}, restArgs...)
		case ".ps1":
			return append([]string{"powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptArg}, restArgs...)
		}
	} else if info.Mode()&0111 != 0 {
		return parts
	}

	if sbParts := parseShebangLine(resolvedPath); len(sbParts) > 0 {
		out := make([]string, 0, len(sbParts)+1+len(restArgs))
		out = append(out, sbParts...)
		out = append(out, scriptArg)
		out = append(out, restArgs...)
		return out
	}

	if interp := fallbackInterpreterByExt(ext); len(interp) > 0 {
		out := make([]string, 0, len(interp)+1+len(restArgs))
		out = append(out, interp...)
		out = append(out, scriptArg)
		out = append(out, restArgs...)
		return out
	}

	return parts
}

func findExistingFile(target, cwd string) (string, os.FileInfo) {
	if target == "" {
		return "", nil
	}
	candidates := []string{target}
	if !filepath.IsAbs(target) && cwd != "" {
		candidates = append([]string{filepath.Join(cwd, target)}, candidates...)
	}
	for _, p := range candidates {
		info, err := os.Stat(p)
		if err == nil && !info.IsDir() {
			return p, info
		}
	}
	return "", nil
}

func parseShebangLine(filePath string) []string {
	f, err := os.Open(filePath)
	if err != nil {
		return nil
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if n == 0 || (err != nil && !errors.Is(err, io.EOF)) {
		return nil
	}
	chunk := bytes.TrimPrefix(buf[:n], []byte{0xEF, 0xBB, 0xBF})
	if !bytes.HasPrefix(chunk, []byte("#!")) {
		return nil
	}
	line := string(chunk[2:])
	if idx := strings.IndexAny(line, "\r\n"); idx >= 0 {
		line = line[:idx]
	}
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil
	}

	cmd := fields[0]
	args := fields[1:]
	if filepath.Base(cmd) == "env" && len(args) > 0 {
		for len(args) > 0 && strings.HasPrefix(args[0], "-") {
			args = args[1:]
		}
		if len(args) == 0 {
			return nil
		}
		cmd = args[0]
		args = args[1:]
	}

	resolvedCmd := resolveInterpreterBinary(cmd)
	out := make([]string, 0, 1+len(args))
	out = append(out, resolvedCmd)
	out = append(out, args...)
	return out
}

func resolveInterpreterBinary(cmd string) string {
	if runtime.GOOS != "windows" {
		if filepath.IsAbs(cmd) {
			if _, err := os.Stat(cmd); err == nil {
				return cmd
			}
		}
	}
	base := filepath.Base(cmd)
	if _, err := exec.LookPath(base); err == nil {
		return base
	}
	if strings.EqualFold(base, "python3") {
		if _, err := exec.LookPath("python"); err == nil {
			return "python"
		}
	}
	return base
}

func fallbackInterpreterByExt(ext string) []string {
	switch ext {
	case ".js", ".mjs", ".cjs":
		return []string{resolveInterpreterBinary("node")}
	case ".py":
		return []string{resolveInterpreterBinary("python3")}
	case ".sh":
		return []string{resolveInterpreterBinary("bash")}
	case ".rb":
		return []string{resolveInterpreterBinary("ruby")}
	case ".pl":
		return []string{resolveInterpreterBinary("perl")}
	case ".php":
		return []string{resolveInterpreterBinary("php")}
	case ".bat", ".cmd":
		if runtime.GOOS == "windows" {
			return []string{"cmd", "/c"}
		}
	case ".ps1":
		if runtime.GOOS == "windows" {
			return []string{"powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File"}
		}
	}
	return nil
}
