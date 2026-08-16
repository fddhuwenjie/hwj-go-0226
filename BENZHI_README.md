# 本地评测容器说明

`benzhi.Dockerfile` 与项目 `Dockerfile` 逐字一致，评测环境因此使用相同的 Go 版本、源码目录、依赖缓存约束和默认命令。`build_benzhi_docker.sh` 仅选择该文件进行构建，不会改变源码或写死处理器架构。

```bash
BUILDER=desktop-linux ./build_benzhi_docker.sh hwj-go-0226-benzhi:amd64 linux/amd64
```

镜像默认在 `/workspace` 进入 Bash，保留完整 Go 工具链和可编辑源码。运行阶段应使用 `--network none`，并设置 `GOPROXY=off` 与 `GOSUMDB=off`，避免从网络补取任何内容。
