package svc

import (
	"os/exec"
	"runtime"
)

// openPath 在系统文件管理器里打开目录。
//
// Windows 用 explorer，macOS 用 open，其它类 Unix（Linux）用 xdg-open。
// 失败只返回 error，不影响调用方其它逻辑。
func openPath(p string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", p)
	case "darwin":
		cmd = exec.Command("open", p)
	default:
		cmd = exec.Command("xdg-open", p)
	}
	return cmd.Start()
}
