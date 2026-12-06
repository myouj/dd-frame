---
name: defect-prevention
description: 从历史缺陷模式反推本次改动的开发防线。Use before implementing any feature that touches auth, tenant data, module wiring, DTO contracts, or migrations, and again before committing. Complements ddd-code-review (merge-time) and e2e-workflow (frontend gate); runs earlier, at design/implementation time.
---

# 缺陷反推防线

在业务变更**开始实现前**和**提交前**使用本 skill。目标不是多写测试，而是让每类已知失误在「真正拥有规则的层」多一道防线。

## Phase 1：实现前——从模式反推遗漏

1. 画出本次改动的链路：**用户动作 → 权威数据/状态 → 各呈现位置或副作用**。标注 Organization / 内部账户 / 角色与当前选择范围；异步工作标明请求、任务、完成、失败、重试分别由谁确认。
2. 打开 [references/defect-patterns.md](references/defect-patterns.md)，只选与改动**相交**的模式，逐项问：
   - 同一值是否在卡片、列表、详情、导出中重复实现？
   - 页面是否可能把旧账户、旧请求、旧授权的结果当成当前结果？
   - 按钮是否只有外观，缺少完整动作与保存后的重新读取？
   - 正常路径之外的拒绝、空值、超时、重复提交由谁处理？
3. 对每个命中模式确定**一个防线**（落在拥有规则的层：授权与持久状态在 service 层，数据口径在契约，交互与请求归属在前端）和**一个最小可观察回归**（契约测试或 e2e）。禁止只补一个与实现同构的断言。

## Phase 2：提交前——证明用户路径闭合

- 沿实际用户动作检查：请求参数 → 服务端结果 → 页面反馈 → 刷新后状态。异步动作必须区分「已受理」与「已完成」；失败或过期结果不能覆盖当前页面。
- 为本次改动选**一个**最有代表性的反例（越权或切换账户、旧响应、零值/缺失、非法或重复输入、保存失败），按风险落在服务测试、契约测试或 e2e 三模式（见 `e2e-workflow`）之一。
- MR 描述中写明：命中的失误模式、依据的契约、防线、回归证据、未验证风险。

## 边界

- 命中模式与现行契约冲突时，以已批准契约为准并显式记录差异（写入 `CONTEXT.md` 的口径变更除外）。
- 本 skill 不替代 `make ci`、架构守卫测试与三审查 skill；它是它们的**前置**输入。
- 基础设施/文档类改动无用户路径时，只需检查 Phase 1 第 2 步中「契约与迁移」相关模式。

## 检查清单

- [ ] 已列出命中模式并逐条给出防线 + 回归
- [ ] 防线落在拥有规则的层，而非同构断言
- [ ] 至少一个代表性反例有自动化验证
- [ ] MR 写明模式、契约依据、证据与未验证风险

## 衔接

- 前置：`requirement-clarify` 产出规格后、`ddd-feature-dev` / `frontend-feature-dev` 实现前调用
- 后续：`ddd-code-review` / `go-code-review` / `security-review`（合并门禁）；前端强制场景进入 `e2e-workflow`
- 发现新的失误模式：追加到 `references/defect-patterns.md` 并注明来源（缺陷单/评审记录）
