//go:build !dev

package config

import (
	"os"
	"path/filepath"
	"strings"
)

// BaseExecutableDir 返回基准目录（优先为可执行文件所在目录；仅在 go run / go test 临时编译路径下回退到工作目录）
func BaseExecutableDir() string {
	exePath, err := os.Executable()
	if err == nil {
		if resolved, rerr := filepath.EvalSymlinks(exePath); rerr == nil {
			exePath = resolved
		}
		dir := filepath.Dir(exePath)
		lowerPath := strings.ToLower(exePath)
		isGoTempRun := strings.Contains(lowerPath, "go-build") ||
			strings.HasSuffix(lowerPath, ".test.exe") ||
			strings.HasSuffix(lowerPath, ".test")
		if !isGoTempRun {
			return dir
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return cwd
}
