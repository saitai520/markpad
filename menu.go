package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// setupMenu builds the native application menu; items emit events the frontend handles.
func setupMenu(app *application.App) *application.Menu {
	menu := app.NewMenu()
	menu.AddRole(application.AppMenu)

	fileMenu := menu.AddSubmenu("文件")
	fileMenu.Add("新建").SetAccelerator("CmdOrCtrl+N").OnClick(func(*application.Context) { app.Event.Emit("menu:new") })
	fileMenu.Add("打开…").SetAccelerator("CmdOrCtrl+O").OnClick(func(*application.Context) { app.Event.Emit("menu:open") })
	fileMenu.Add("保存").SetAccelerator("CmdOrCtrl+S").OnClick(func(*application.Context) { app.Event.Emit("menu:save") })
	fileMenu.AddSeparator()
	fileMenu.Add("关闭窗口").SetAccelerator("CmdOrCtrl+W").OnClick(func(*application.Context) { app.Event.Emit("ask-close") })

	editMenu := menu.AddSubmenu("编辑")
	editMenu.Add("撤销").SetAccelerator("CmdOrCtrl+Z").OnClick(func(*application.Context) { app.Event.Emit("menu:undo") })
	editMenu.Add("重做").SetAccelerator("Shift+CmdOrCtrl+Z").OnClick(func(*application.Context) { app.Event.Emit("menu:redo") })
	editMenu.AddSeparator()
	editMenu.Add("剪切").SetAccelerator("CmdOrCtrl+X").SetRole(application.Cut)
	editMenu.Add("拷贝").SetAccelerator("CmdOrCtrl+C").SetRole(application.Copy)
	editMenu.Add("粘贴").SetAccelerator("CmdOrCtrl+V").SetRole(application.Paste)
	editMenu.Add("全选").SetAccelerator("CmdOrCtrl+A").SetRole(application.SelectAll)

	viewMenu := menu.AddSubmenu("视图")
	viewMenu.Add("切换编辑/预览").SetAccelerator("CmdOrCtrl+/").OnClick(func(*application.Context) { app.Event.Emit("menu:toggle-mode") })
	viewMenu.Add("全屏").SetAccelerator("Ctrl+CmdOrCtrl+F").SetRole(application.FullScreen)
	themeMenu := viewMenu.AddSubmenu("主题")
	themes := []struct{ id, name string }{
		{"warm", "暖纸"}, {"pure", "纯白"}, {"dark", "墨夜"},
		{"green", "豆青"}, {"vsc-dark", "VS Code 深"}, {"vsc-light", "VS Code 浅"},
	}
	for _, t := range themes {
		id := t.id
		themeMenu.Add(t.name).OnClick(func(*application.Context) { app.Event.Emit("menu:theme", id) })
	}

	menu.AddRole(application.WindowMenu)
	return menu
}
