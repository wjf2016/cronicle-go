package monitor

import (
	"os"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

// ProcessUsage 表示进程树的 CPU 与内存使用量
type ProcessUsage struct {
	CPUPercent float64
	MemBytes   uint64
}

// SampleProcessTree 递归统计指定 PID 及其所有子孙进程的 CPU% 与 RSS 内存字节数
func SampleProcessTree(rootPID int) ProcessUsage {
	if rootPID <= 0 {
		return ProcessUsage{}
	}
	procs, err := process.Processes()
	if err != nil {
		p, perr := process.NewProcess(int32(rootPID))
		if perr != nil {
			return ProcessUsage{}
		}
		return sampleSingle(p)
	}

	childrenMap := make(map[int32][]*process.Process)
	var root *process.Process
	for _, p := range procs {
		if int(p.Pid) == rootPID {
			root = p
		}
		ppid, err := p.Ppid()
		if err == nil {
			childrenMap[ppid] = append(childrenMap[ppid], p)
		}
	}
	if root == nil {
		return ProcessUsage{}
	}

	var total ProcessUsage
	queue := []*process.Process{root}
	visited := map[int32]bool{root.Pid: true}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		u := sampleSingle(cur)
		total.CPUPercent += u.CPUPercent
		total.MemBytes += u.MemBytes

		for _, child := range childrenMap[cur.Pid] {
			if !visited[child.Pid] {
				visited[child.Pid] = true
				queue = append(queue, child)
			}
		}
	}
	return total
}

func sampleSingle(p *process.Process) ProcessUsage {
	var u ProcessUsage
	if cpu, err := p.CPUPercent(); err == nil {
		u.CPUPercent = cpu
	}
	if mem, err := p.MemoryInfo(); err == nil && mem != nil {
		u.MemBytes = mem.RSS
	}
	return u
}

// SampleSelf 采样当前 Go 调度服务自身资源占用
func SampleSelf() (float64, uint64) {
	u := SampleProcessTree(os.Getpid())
	if u.MemBytes == 0 {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		u.MemBytes = ms.Sys
	}
	return u.CPUPercent, u.MemBytes
}

// KillProcessTree 跨平台安全终止进程树
func KillProcessTree(pid int, graceSec int) error {
	return terminatePlatformTree(pid, graceSec)
}

func waitAndForceKillUnix(pid int, graceSec int) error {
	if graceSec <= 0 {
		graceSec = 5
	}
	deadline := time.Now().Add(time.Duration(graceSec) * time.Second)
	for time.Now().Before(deadline) {
		if !IsProcessAlive(pid) {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	p, err := process.NewProcess(int32(pid))
	if err == nil {
		_ = p.Kill()
	}
	return nil
}
