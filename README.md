# My 系统信息!!

一个 macOS 菜单栏小工具，用 [MyGo](https://github.com/egoist/mygo) 的原生 UI
编写（纯 Go，无 cgo、无 WebView）。点击菜单栏图标弹出面板，显示：

- 当前 IP 地址
- 当前登录用户
- 主机名
- 用户家目录
- Bonjour 主机名

![My 系统信息!! 的面板](docs/screenshot.png)

每条信息右侧都有「复制」按钮，点击即复制到剪贴板，按钮短暂显示 ✓。
面板每次打开都会重新读取系统信息，网络地址变化后无需重启。

首次启动打包后的应用时，会询问一次是否开机自启；回答后不再询问。
之后可以在菜单栏图标的右键菜单中随时切换「开机自启」。

## 运行

需要 Go 1.27+：

```sh
go tool mygo dev
```

开发模式（`mygo dev`）不会弹出开机自启的首次询问，也不会注册登录项；请用打包后的应用测试。

点击菜单栏中的 ⓘ 图标即可打开面板。右键图标有「显示系统信息」「开机自启」和「退出」菜单。

## 打包

```sh
go tool mygo build
```

构建结果在 `build/darwin-<arch>/` 下，包括 `My 系统信息!!.app` 和 `.dmg` 安装镜像。

## 测试

```sh
go test
```

## 代码结构

| 文件 | 内容 |
|---|---|
| `main.go` | 菜单栏图标、弹出面板与视图 |
| `system.go` | 读取 IP、主机名、登录用户和家目录 |
| `autostart.go` | 首次启动的开机自启询问与状态记录 |
| `icon.go` | 用代码绘制的模板图标 |
| `main_test.go` | 无窗口的视图测试 |
| `mygo.json` | 应用名称、标识符和 `LSUIElement`（不显示 Dock 图标） |

## 许可证

[MIT](LICENSE) © Kxrr