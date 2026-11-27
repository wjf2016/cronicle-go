//go:build dev

package config

import "os"

// BaseExecutableDir 在 dev 模式下使用当前工作目录作为基准目录，避免临时构建目录影响持久化配置与数据路径
func BaseExecutableDir() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return cwd
}
