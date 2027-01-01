# Changelog

## v0.2.0
_发布日期：2027-01-01_

- feat: `examples/main.go` 由占位实现改写为可运行示例（基于 `go-memory-storage` 真实存储，监听器打印 action 名与错误），原先 9 处 `panic("implement me")` 全部消除；`GOWORK=off go run ./examples` 实测输出 GetTime→Create→Get→Delete→Close 五条 action。
- refactor: `convertRecoveryToError` 的 panic 值转换改为按键类型分派（string 原样、error 保留 `errors.Is` 语义、`fmt.Stringer` 取 `String()`、其它 `%#v` 兜底），并对 `String()` 自身 panic 的坏值降级为占位串，日志路径不会再二次崩溃；新增 `TestPanicValueString` 5 个子用例。
- ci: workflow 改用 `go-version-file` 读取 go.mod 的 Go 版本，不再写死 1.23/1.25

## v0.0.8
_发布日期：2026-10-23_

- ci: test with minimum supported Go version

## v0.0.7
_发布日期：2026-10-23_

- build: use published go-events v0.0.5

## v0.0.6
_发布日期：2026-10-12_

- build: 依赖改为已发布的 go-storage v0.0.3，移除本地 replace
- 更新 go-storage-events
- feat: 示例代码实现 Capabilities()

## v0.0.5
_发布日期：2023-08-13_

- Merge pull request #3 from storage-lock/dev
- typo: Insert --> Create

## v0.0.4
_发布日期：2023-08-13_

- Merge pull request #2 from storage-lock/dev
- feat: 增加WithVersion操作时的miss action result

## v0.0.3
_发布日期：2023-08-13_

- Merge pull request #1 from storage-lock/dev
- feat: 抽取action、payload名称为常量
- upgrade go-storage from v0.0.1 to v0.0.2

## v0.0.2
_发布日期：2023-08-07_

- upgrade go-storage from v0.0.1 to v0.0.2
- 完善文档与示例

## v0.0.1
_发布日期：2023-08-07_

- 完善文档与示例

## v0.1.1
_发布日期：2026-12-30_

- build: 依赖对齐到 go-storage v0.2.0
