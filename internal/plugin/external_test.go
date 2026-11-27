package plugin

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"cronicle-go/internal/model"
)

func TestResolveExternalCommand(t *testing.T) {
	dir := t.TempDir()

	jsFile := filepath.Join(dir, "worker.js")
	if err := os.WriteFile(jsFile, []byte("#!/usr/bin/env node\nconsole.log('ok')\n"), 0644); err != nil {
		t.Fatalf("write js failed: %v", err)
	}
	got := resolveExternalCommand(jsFile, []string{jsFile, "--arg1"}, "")
	want := []string{"node", jsFile, "--arg1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("shebang js: want %v, got %v", want, got)
	}

	// 含空格路径且未加引号
	spacedDir := filepath.Join(dir, "my plugin")
	if err := os.MkdirAll(spacedDir, 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	spacedJS := filepath.Join(spacedDir, "index.js")
	if err := os.WriteFile(spacedJS, []byte("#!/usr/bin/env node\n"), 0644); err != nil {
		t.Fatalf("write spaced js failed: %v", err)
	}
	parts, err := splitCommandArgs(spacedJS)
	if err != nil {
		t.Fatalf("split failed: %v", err)
	}
	gotSpaced := resolveExternalCommand(spacedJS, parts, "")
	wantSpaced := []string{"node", spacedJS}
	if !reflect.DeepEqual(gotSpaced, wantSpaced) {
		t.Fatalf("spaced path: want %v, got %v", wantSpaced, gotSpaced)
	}

	// 无 Shebang 的 Python 脚本按扩展名回退
	pyFile := filepath.Join(dir, "task.py")
	if err := os.WriteFile(pyFile, []byte("print('hello')\n"), 0644); err != nil {
		t.Fatalf("write py failed: %v", err)
	}
	gotPy := resolveExternalCommand(pyFile, []string{pyFile}, "")
	if len(gotPy) != 2 || gotPy[1] != pyFile || (!strings.HasPrefix(gotPy[0], "python")) {
		t.Fatalf("fallback py: unexpected %v", gotPy)
	}

	// 显式指定解释器（非本地文件名）保持原样
	explicit := []string{"node", jsFile}
	gotExp := resolveExternalCommand("node "+jsFile, explicit, "")
	if !reflect.DeepEqual(gotExp, explicit) {
		t.Fatalf("explicit command: want %v, got %v", explicit, gotExp)
	}
}

func TestRunExternalNodeScriptDirectly(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not found in PATH")
	}

	dir := t.TempDir()
	scriptPath := filepath.Join(dir, "direct.js")
	script := `#!/usr/bin/env node
const rl = require('readline').createInterface({ input: process.stdin });
rl.on('line', (line) => {
  const job = JSON.parse(line);
  process.stdout.write(JSON.stringify({ code: 0, complete: 1, description: 'ok:' + (job.params && job.params.msg) }) + '\n');
  rl.close();
});
`
	if err := os.WriteFile(scriptPath, []byte(script), 0644); err != nil {
		t.Fatalf("write script failed: %v", err)
	}

	logPath := filepath.Join(dir, "job.log")
	lw, err := NewLogWriter(logPath, nil)
	if err != nil {
		t.Fatalf("NewLogWriter failed: %v", err)
	}
	defer lw.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	job := &model.Job{
		ID:      "jtest001",
		Event:   "ev001",
		Command: scriptPath,
		Params:  map[string]any{"msg": "shebang-ok"},
	}
	code, desc := runExternalPlugin(ctx, job, nil, lw, RunCallbacks{})
	if code != 0 || desc != "ok:shebang-ok" {
		t.Fatalf("expected code=0 desc='ok:shebang-ok', got code=%d desc=%q", code, desc)
	}
}

func TestStripANSIAndLogWriter(t *testing.T) {
	raw := "\x1b[33m❯\x1b[39m 运行构建: kp7_web_ops\n\x1b[32m✔\x1b[39m Prepare\n"
	want := "❯ 运行构建: kp7_web_ops\n✔ Prepare\n"
	if got := StripANSI(raw); got != want {
		t.Fatalf("StripANSI mismatch: want %q, got %q", want, got)
	}

	dir := t.TempDir()
	logPath := filepath.Join(dir, "ansi.log")
	var streamed strings.Builder
	lw, err := NewLogWriter(logPath, func(chunk string) {
		streamed.WriteString(chunk)
	})
	if err != nil {
		t.Fatalf("NewLogWriter failed: %v", err)
	}
	lw.WriteString(raw)
	lw.Close()

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(data) != want || streamed.String() != want {
		t.Fatalf("LogWriter did not strip ANSI cleanly: file=%q stream=%q", string(data), streamed.String())
	}
}
