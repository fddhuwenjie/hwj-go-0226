# JSON 命令接口

命令行每次读取一行 JSON。成功响应包含 `ok: true` 和 `data`；失败响应包含 `ok: false`、稳定的 `code` 与错误说明。解码器拒绝未知字段、多个 JSON 值和超过一兆字节的单行输入。

## 登记员工

动作名为 `add_employee`。员工必须提供唯一编号、至少一项技能、至少一个可用时间窗和大于零的每周分钟上限。时间使用带时区的 RFC 3339 格式。

```json
{"action":"add_employee","employee":{"id":"e-01","skills":["lead","cashier"],"availability":[{"start":"2031-03-02T00:00:00Z","end":"2031-03-10T00:00:00Z"}],"max_weekly_minutes":2400}}
```

## 登记班次

动作名为 `add_shift`。`needs` 的键是岗位名，值是该岗位需要的人数。班次起止时间必须对齐到整分钟。

```json
{"action":"add_shift","shift":{"id":"shift-01","start":"2031-03-03T08:00:00Z","end":"2031-03-03T16:00:00Z","needs":{"lead":1,"cashier":1}}}
```

## 自动排班

动作名为 `generate`。所列班次会被整体重新生成；任何班次无法满足时，不改变原有分配。

```json
{"action":"generate","shift_ids":["shift-01"]}
```

## 批量调整

动作名为 `batch_adjust`。每个元素给出某个班次的完整替换分配。所有替换会与未调整班次一起校验，任一失败则整批回滚。

```json
{"action":"batch_adjust","replacements":[{"shift_id":"shift-01","assignments":[{"role":"lead","employee_id":"e-01"},{"role":"cashier","employee_id":"e-02"}]}]}
```

## 换班申请和审批

`request_swap` 要求申请人确实在原班次中，对方也确实在目标班次中。`decide_swap` 拒绝时只改变申请状态，批准时会重新检查技能、可用时段、休息时间与周工时后再交换。

```json
{"action":"request_swap","requester_id":"e-01","offered_shift_id":"shift-01","counterparty_id":"e-02","requested_shift_id":"shift-02"}
{"action":"decide_swap","swap_id":"swap-000001","approve":true}
```

## 查询快照

```json
{"action":"snapshot"}
```
