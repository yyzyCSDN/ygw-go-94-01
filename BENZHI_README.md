基于 Go 实现的医院中心供氧与吸引系统项目，一款医疗供气控制服务，完成中心供氧压力/流量控制、真空吸引、备用气源切换与故障告警管理。

# MedicalGasSystem

MedicalGasSystem 是医院中心供氧与吸引系统的医疗供气控制服务。系统对病房、手术室等病区进行中心供氧压力与流量控制，采集供氧压力与流量，驱动主备气源自动切换，联动真空吸引系统保持负压稳定，并在压力异常、切换失败、恢复回写失败等场景下产生告警与恢复记录，逐条写入运行记录。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/medicalgas -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `GET /healthz` 健康检查
- `GET /api/v1/oxy` 查询中心供氧状态
- `POST /api/v1/oxy/supply` 下发供氧指令
- `POST /api/v1/oxy/restore` 供氧恢复
- `GET /api/v1/source` 查询气源状态
- `POST /api/v1/source/switch` 切换备用气源
- `POST /api/v1/source/manual` 现场手动切换
- `GET /api/v1/vacuum` 查询真空吸引状态
- `POST /api/v1/vacuum/start` 启动真空吸引
- `POST /api/v1/vacuum/stop` 停止真空吸引
- `GET /api/v1/press` 查询压力流量监测
- `POST /api/v1/press/telemetry` 上报压力流量遥测
- `GET /api/v1/zone` 查询病区供气
- `POST /api/v1/zone/pressure` 更新病区压力
- `GET /api/v1/alarm` 查询告警
- `GET /api/v1/record` 查询运行记录
- `POST /api/v1/record/rotate` 轮转运行记录

## 状态机

- 供氧：idle -> supplying -> low -> switching -> idle
- 气源：primary -> failing -> backup -> restored
- 真空：idle -> drawing -> stable -> idle
