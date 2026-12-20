## 变更说明

请简述本次 PR 解决的问题或新增的功能：

- 

## 关联 Issue

Closes #

## 变更类型

- [ ] 新功能（feat）
- [ ] Bug 修复（fix）
- [ ] 重构 / 性能优化（refactor / perf）
- [ ] 文档 / 运维配置（docs / chore）

## 检查清单

- [ ] 若涉及数据库表结构变更，已同步提供 SQLite 与 PostgreSQL 双份迁移脚本
- [ ] 后台管理接口已正确挂载 `auth.RequireAdmin` 权限校验
- [ ] 本地已通过 `npm --prefix frontend run build`
- [ ] 本地已通过 `gofmt -l .`、`go vet ./...`、`go test -count=1 ./...`
