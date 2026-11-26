//go:build !dev

package croniclego

import (
	"embed"
	"io/fs"
)

//go:embed all:frontend/dist
var embeddedFrontend embed.FS

// FrontendFS 返回内嵌的前端构建静态文件系统
func FrontendFS() (fs.FS, error) {
	return fs.Sub(embeddedFrontend, "frontend/dist")
}
