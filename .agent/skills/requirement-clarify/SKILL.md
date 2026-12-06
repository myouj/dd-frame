---
name: requirement-clarify
description: Clarify vague product requirements into structured, implementable specs with use cases, domain concepts, acceptance criteria, and open questions. Use at the START of any feature work when the user gives a rough idea, ambiguous description, or asks to plan before coding. Produces a requirement spec that feeds directly into ddd-feature-dev.
---

# 需求澄清

把模糊的产品描述转化为可落地的需求规格，作为 `ddd-feature-dev` 的输入。

## 何时使用

- 用户描述了功能想法但缺少边界、规则、验收标准
- 需求中存在歧义、未定义的状态、未说明的异常场景
- 需要在编码前对齐理解、产出方案

## 工作流程

### Step 1：复述与确认目标

用自己的话复述需求核心，确认「要解决什么问题」而非「要实现什么功能」。

```
目标：解决 [用户/系统] 在 [场景] 下的 [痛点]
价值：[业务价值]
```

### Step 2：识别限界上下文

- 这个功能属于哪个业务域？
- 与现有模块（auth / order）有无交互？
- 是否需要新建 `internal/{module}` 模块？

### Step 3：梳理用例清单

区分入站用例与出站依赖：

```markdown
### 入站用例（用户/系统触发）
- UC-1 创建 XX：前置条件 / 触发 / 结果
- UC-2 提交 XX
- UC-3 取消 XX

### 出站依赖（需要外部能力）
- 持久化：XX 仓储
- 外部系统：支付 / 库存 / 通知
```

### Step 4：定义领域模型草案

| 概念 | 类型 | 说明 |
|------|------|------|
| XX | 聚合根 | 外部访问唯一入口 |
| XXStatus | 枚举 | 状态流转：Draft → Submitted → Cancelled |
| Money | 值对象 | 不可变，整数分 |

列出状态机，明确每个状态允许的操作。

### Step 5：编写验收标准

每个用例用 Given-When-Then 格式：

```markdown
#### UC-1 创建 XX
- Given 用户已认证且具备 xx:create 权限
- When 提交合法参数
- Then 返回创建成功，状态为 Draft
- And 领域事件/通知已发出
- And 参数非法时返回 40000
- And 状态冲突时返回 40900
```

必须覆盖：
- 正常路径
- 参数校验失败
- 权限不足
- 状态冲突
- 资源不存在
- 外部依赖失败

### Step 6：列出待确认问题

把无法从需求推断的内容整理成问题清单，按阻塞程度排序：

```markdown
[P0 阻塞] 订单取消后是否允许退款？退款流程由哪个模块负责？
[P1 重要] 列表分页上限是多少？
[P2 可选] 是否需要导出功能？
```

## 输出规格

```markdown
# [功能名] 需求规格

## 1. 目标与范围
## 2. 限界上下文
## 3. 用例清单
## 4. 领域模型草案（含状态机）
## 5. 验收标准（Given-When-Then）
## 6. 非功能需求（权限 / 性能 / 审计）
## 7. 待确认问题
```

## 关键原则

- 不替用户做业务决策，歧义必须列为问题而非自行假设
- 区分「需求」与「实现方案」，规格阶段不锁定技术细节
- 每个用例必须有可验证的验收标准
- 输出确认后再进入 `ddd-feature-dev`

## 衔接

需求确认后：
1. 用户确认的新口径/术语/边界写入根 `CONTEXT.md`（追加式，见其使用规则）
2. 涉及架构选型变更的，同步在 `docs/adr/` 建 ADR
3. 实现前调用 `defect-prevention` 识别命中模式并定防线
4. 调用 `ddd-feature-dev` 按 DDD 分层实现
5. 调用 `api-design` 设计 HTTP 接口
6. 调用 `tdd-workflow` 补齐测试
