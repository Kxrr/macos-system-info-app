# 项目约定

- 修改代码后**不需要运行 `gofmt` 和 `go test`**，直接构建即可（`just package-app` 或 `just run-app`）。

# MyGo 要点

- `go tool mygo dev` 热重载，`go tool mygo build` 打包。
- UI 用 `ui` 包。
- `Tray`/`Flyout`/`Clipboard`/`SetOpenAtLogin`，配置 `mygo.json`。