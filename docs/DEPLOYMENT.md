# 容器部署与离线验收

项目提供面向 `linux/amd64` 和 `linux/arm64` 的同一份 Dockerfile。基础镜像使用官方 Go 1.26.5 多架构摘要，模块语言版本保持 Go 1.21，容器设置 `GOTOOLCHAIN=local`。

Dockerfile 先复制 `go.mod` 和 `go.sum`，在独立层准备依赖，再复制完整源码。镜像构建阶段只在 `/tmp` 的源码副本中执行 `go build ./...`，不会运行测试，也不会在 `/workspace` 留下构建产物。最终镜像保留源码、编译器和 Bash，便于在隔离环境中测试与编辑。

构建使用仓库内 `build_docker.sh`，评测入口使用 `build_benzhi_docker.sh`。两个脚本都接受镜像名和平台参数，并通过 `BUILDER` 环境变量选择本机 builder。构建传入 `--network none`，所以必须先准备好锁定基础镜像；项目没有第三方模块，不需要联网下载 Go 依赖。

启动时应继续使用 `--network none`。验收需检查 `go version`、`go env GOOS GOARCH GOTOOLCHAIN`，再执行全量测试和构建。检查结束后还应确认 `/workspace` 没有 `.git`、日志、缓存或宿主机路径，并核对源码树未被验证命令修改。
