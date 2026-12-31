# Changelog

## Unreleased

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
