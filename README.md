<div align="center">

# MarkPad

**一款简洁优雅的开源 Markdown 编辑器**

基于 [Wails v3](https://v3.wails.io/) 构建 · Go 后端 + Web 前端，打包为原生桌面应用

![MarkPad 界面](imgs/image.png)

</div>

---

## ✨ 特性

- 📝 **Markdown 编辑与实时预览**
- 📂 **打开 / 另存为** —— 支持 `.md`、`.markdown`、`.txt`
- 💾 **未保存提醒** —— 关闭窗口前会确认，防止丢失内容
- 🍃 **原生体验** —— macOS 半透明标题栏、系统原生菜单与文件对话框
- 🗂 **命令行启动** —— 直接 `markpad file.md` 打开指定文件

## 🚀 快速开始

### 开发模式

```bash
wails3 dev
```

启动应用并开启前端 / 后端热重载。

### 构建生产版本

```bash
wails3 build
```

产物输出在 `build` 目录。

## 🛠 技术栈

| 层 | 技术 |
|---|---|
| 桌面框架 | [Wails v3](https://v3.wails.io/) |
| 后端 | Go |
| 前端 | Vite + TypeScript |

## 📁 项目结构

```
markpad/
├── main.go           # 应用入口：窗口、菜单、事件
├── fileservice.go    # 文件服务：打开 / 保存 / 关闭确认
├── menu.go           # 原生菜单定义
└── frontend/         # 前端源码（Vite）
    └── src/
```

## 🤝 参与贡献

欢迎提交 Issue 和 Pull Request。

## 📄 许可证

待定
