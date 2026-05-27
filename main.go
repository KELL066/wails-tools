package main

import (
	"context"
	"embed"
	"wails/handler"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the app structure
	app := NewApp()
	picture := handler.NewPicture()
	encryption := handler.NewEncryption()
	devtools := handler.NewDevtools()

	// Create application with options
	err := wails.Run(&options.App{
		Title:      "HuiYuDev Tools Manager", // 窗口标题
		Width:      1024,                     // 窗口初始宽度（像素）
		Height:     768,                      // 窗口初始高度（像素）
		Fullscreen: false,                    // 是否全屏启动
		AssetServer: &assetserver.Options{ // 静态资源服务器配置（前端文件）
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1}, // 窗口背景色（RGBA 格式）
		OnStartup: func(ctx context.Context) {
			app.startup(ctx)
			picture.OnStartup(ctx)
		},
		Bind: []interface{}{ // 绑定给前端的 Go 结构体（会自动生成 JS 调用代码）
			app,
			picture,
			encryption,
			devtools,
		},
		Mac: &mac.Options{
			// TitleBar: mac.TitleBarDefault(), // 标题栏：Default / Hidden / HiddenInset
			// Appearance:           mac.NSAppearanceNameDarkAqua, // 外观：Aqua / DarkAqua / VibrantDark 等
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableZoom:          false,
			About: &mac.AboutInfo{
				Title:   "HuiYuDev Tools Manager",
				Message: "版本 1.0.0",
			},
		},

		Windows: &windows.Options{
			Theme: windows.SystemDefault, // SystemDefault / Dark / Light
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
