//go:build windows

package monitor

import (
	"os/exec"
	"strconv"
	"syscall"

	"github.com/shirou/gopsutil/v4/process"
)

// ConfigureCmdForGroup 在 Windows 下创建独立进程组
func ConfigureCmdForGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}

// ConfigureCmdDetached 在 Windows 下以独立进程组且脱离控制台方式运行
func ConfigureCmdDetached(cmd *exec.Cmd) {
	const detachedProcess = 0x00000008
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | detachedProcess,
	}
}

// IsProcessAlive 检查指定 PID 是否仍在运行
func IsProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	exists, err := process.PidExists(int32(pid))
	return err == nil && exists
}

// terminatePlatformTree 在 Windows 上优先使用 taskkill /PID /T /F 彻底清理进程树
func terminatePlatformTree(pid int, _ int) error {
	if pid <= 0 {
		return nil
	}
	cmd := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F")
	if err := cmd.Run(); err == nil {
		return nil
	}
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return nil
	}
	return p.Kill()
}
