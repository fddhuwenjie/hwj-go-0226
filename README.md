# 员工排班工具

这是一个面向门店和小型运营团队的内存排班工具。它通过逐行 JSON 命令维护员工、可用时段、岗位技能、班次需求、排班结果和换班审批，并确保一次请求要么整体成功，要么不改变已有排班。

## 主要能力

- 根据岗位需求、技能和可用时段自动生成排班。
- 校验班次重叠、最短休息时间和按 UTC 周一划分的每周工时上限。
- 正确拆分跨周班次的工时，例如周日 23:00 到周一 01:00 会分别计入两周。
- 原子替换多个班次的分配，任一约束不满足时整批拒绝。
- 创建换班申请，由审批动作在重新校验双方排班后一次完成交换。
- 对并发查询和修改提供进程内同步保护，返回值与内部状态隔离。

## 本地运行

项目要求 Go 1.26.5 工具链，并固定使用 `GOTOOLCHAIN=local`。模块语言版本为 Go 1.21。

```bash
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test ./... -count=1
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go run ./cmd/roster < examples/demo.jsonl
```

程序从标准输入逐行读取一个 JSON 对象，并逐行输出结果。默认最短休息时间为 11 小时，可通过 `-min-rest=8h` 调整。命令格式见 [接口说明](docs/API.md)，约束和跨周口径见 [排班规则](docs/RULES.md)。

## 容器构建

仓库镜像固定使用官方 Go 1.26.5 多架构摘要。构建脚本不会联网补取依赖，要求本机的 buildx builder 已缓存对应平台的基础镜像；缓存缺失时构建会直接失败。

```bash
BUILDER=desktop-linux ./build_docker.sh hwj-go-0226:amd64 linux/amd64
BUILDER=desktop-linux ./build_docker.sh hwj-go-0226:arm64 linux/arm64
```

脚本中的 builder 默认值是 `default`，上面的 `desktop-linux` 只是本机示例，不写入镜像或项目配置。两个平台均可断网验收：

```bash
docker run --rm --network none --platform linux/amd64 hwj-go-0226:amd64 bash -lc 'go version && go env GOOS GOARCH GOTOOLCHAIN && go test ./... -count=1 && go build ./...'
docker run --rm --network none --platform linux/arm64 hwj-go-0226:arm64 bash -lc 'go version && go env GOOS GOARCH GOTOOLCHAIN && go test ./... -count=1 && go build ./...'
```

容器保留完整源码与 Go 工具链，工作目录为 `/workspace`，默认进入 Bash。部署与离线检查细节见 [容器部署说明](docs/DEPLOYMENT.md)。
