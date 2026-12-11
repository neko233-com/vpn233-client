# Tasks — v0923-delay-test-fix

- [x] `core.DelayTestURL` / `DelayFallbackURL` / `DelayURL()`，组测速 API 同步 HTTPS
- [x] `testNodeDelays()`：8 路并发、6s 超时、保留部分成功结果
- [x] `testDelays()`：首选地址全败时用 gstatic 重试一次，统一提示
- [x] `TestGroup` / `TestAll` 改为逐节点测速并去重
- [x] `uniqueNodeNames()` / `isNodeTarget()` 过滤内置目标，补单测
- [x] 节点列表 `nodeSort` 默认「延迟」
- [x] `gofmt -w .`、`go test ./...`、`go tool mygo vet .` 全绿
- [x] 发版 0.9.23 并升级本机