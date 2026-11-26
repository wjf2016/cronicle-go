//go:build !windows

package monitor

import (
	"os/exec"
	"syscall"
)

// ConfigureCmdForGroup 配置子进程独立进程组，便于整体终止进程树
func ConfigureCmdForGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}

// ConfigureCmdDetached 配置子进程在主进程退出后继续独立运行
func ConfigureCmdDetached(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
}

// IsProcessAlive 检查指定 PID 是否仍在运行
func IsProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

// terminatePlatformTree 先发 SIGTERM 给进程组，超时后发 SIGKILL
func terminatePlatformTree(pid int, graceSec int) error {
	if pid <= 0 {
		return nil
	}
	_ = syscall.Kill(-pid, syscall.SIGTERM)
	_ = syscall.Kill(pid, syscall.SIGTERM)
	return waitAndForceKillUnix(pid, graceSec)
}
