# Tasks

- [x] `App.SetBackground` + `pollInterval`，两处轮询改为自适应
- [x] `main.go` 隐藏/显示/启动即隐藏三处写入背景状态
- [x] `PatchConfig` 删除 `listeners`，补测试 `TestPatchConfigDropsForeignListeners`
- [x] `bootCore` TUN 失败回退系统代理并 Toast
- [x] 实测：托盘后台 CPU 0.12s→0.05s/20s；preview 目录 TUN 失败后 google 200
- [x] gofmt / go build / go test / mygo vet
