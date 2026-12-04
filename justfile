# 列出所有可用命令
default:
    @{{just_executable()}} --list

# 以开发模式运行应用：修改 Go 代码后自动重新构建并重启
run-app:
    go tool mygo dev

# 打包应用：生成 .app 和 .dmg，输出到 build/darwin-<arch>/
package-app:
    go tool mygo build

# 打开已打包的应用
open-app:
    @open "build/darwin-$(go env GOARCH)/My 系统信息!!.app"

# 运行测试
test:
    go test ./...

# 清理构建与开发产物
clean:
    rm -rf build .mygo
