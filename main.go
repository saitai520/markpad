package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "MarkPad",
		Description: "An open-source markdown editor",
		Services: []application.Service{
			application.NewService(&FileService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	appWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "MarkPad",
		Width:  1120,
		Height: 740,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(250, 247, 242),
		URL:              "/",
	})

	app.Menu.Set(setupMenu(app))

	// 用户点关闭时先问前端是否可以关（前端确认后调用 CloseNow 强制关闭）
	app.Event.On("common:WindowClosing", func(e *application.CustomEvent) {
		app.Event.Emit("ask-close")
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
