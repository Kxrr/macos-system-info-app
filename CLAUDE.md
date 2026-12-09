# 项目约定

- 修改代码后**不需要运行 `gofmt` 和 `go test`**，直接构建即可（`just package-app` 或 `just run-app`）。
- 每次更新功能后递增 `mygo.json` 的 `version`（当前 `0.3.0`）。
- 每次版本更新时，同步更新界面截图 `docs/screenshot.png`，并把 README 图片链接的 `?v=` 改为新版本号（避免缓存）。
- 改动 `version` 并提交后，创建并推送对应的 git tag（如 `v0.3.0`）。

# MyGo 要点

- `go tool mygo dev` 热重载，`go tool mygo build` 打包。
- UI 用 `ui` 包。
- `Tray`/`Flyout`/`Clipboard`/`SetOpenAtLogin`，配置 `mygo.json`。