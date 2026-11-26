//go:build dev

package croniclego

import "io/fs"

// FrontendFS 在 dev 模式下跳过静态资源内嵌以加速后端热重载编译
func FrontendFS() (fs.FS, error) {
	return nil, nil
}
