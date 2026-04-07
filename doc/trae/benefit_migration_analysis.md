# 权益逻辑迁移分析与行业设计方案

## 1. 当前业务逻辑分析

通过代码走查 (`internal/model/manage/client.go`, `device_model.go`, `client_benefit.go`)，目前的权益逻辑如下：

### 1.1 数据结构现状
- **Client (客户表)**:
    - 持有 `DefaultBenefitID`: 关联 `ClientBenefit` 表，表示客户默认拥有的权益套餐。
    - 持有 `BenefitExpireAt`: 记录权益的过期时间点。
    - 持有 `BenefitDurationMonths`: 记录权益时长（月）。
    - **核心逻辑**: 权益是绑定在“客户账户”上的，整个客户下的所有设备/资源共享或继承这个过期时间（具体继承逻辑隐含在业务中，但数据模型上字段在 Client 表）。

- **DeviceModel (设备类型表)**:
    - 持有 `ClientBenefitID`: 关联 `ClientBenefit` 表。
    - **现状**: 虽然 `DeviceModel` 也有权益引用，但根据您的描述和 `Client` 表结构，目前的“有效性判断”和“充值续期”主要围绕 `Client` 的 `BenefitExpireAt` 进行。
    - **DeviceModel** 上的 `ClientBenefitID` 目前可能更多用于定义该型号设备 *默认* 应该对应什么权益模板，而不是记录其实际的有效期状态。

- **ClientBenefit (权益模板表)**:
    - 定义了权益的具体内容（Quota, Price, Name）。是一个静态的元数据表。

### 1.2 存在的问题
1. **绑定对象不符合新需求**: 权益目前强绑定在 `Client`，而业务通过 `DeviceModel` 来区分不同设备的权益（如不同型号可能有不同的收费标准或时长），需要将权益下沉到 `DeviceModel` 维度。
2. **过期逻辑实现简单**: 仅依靠一个 `ExpireAt` 字段，缺乏历史记录。如果出现争议或需要审计（例如客户声称充值了但过期时间不对），无法追溯。
3. **缺乏充值事实表**: 没有记录“某时某刻充值了多少钱/多久”的流水表。

---

## 2. 行业通用设计方案 (Best Practices)

在SaaS或IoT行业中，对于“设备/租户权益”的设计，通常遵循以下范式：

### 2.1 核心设计理念
1. **权益实例与权益模板分离**:
    - **模板 (Product/Plan)**: 定义有什么服务，多少钱（目前的 `ClientBenefit`）。
    - **实例 (Subscription/Instance)**: 谁（DeviceModel/Device），买了哪个模板，从什么时候到什么时候。

2. **记账与状态分离 (Fact vs State)**:
    - **充值记录表 (Recharge Record / Order)**: 这是一个 **Fact Table**（事实表），只增不改。记录每一次充值行为（Who, When, Amount, DurationAdded）。
    - **当前状态 (Current State)**: 也就是 `ExpireAt`。这既可以是一个计算字段（每次查询聚合所有充值记录），也可以为了性能在主表（如 `DeviceModel`）上做一个缓存字段（Denormalization）。**最佳实践**是保留 `ExpireAt` 字段用于快速查询，但必须由充值记录的写入事务来更新它。

3. **过期处理**:
    - **接口验证 (Validation)**: 业务接口（如设备鉴权、API调用）会检查 `CurrentTime < ExpireAt`。

### 2.2 推荐的迁移方案设计

根据您的需求，我们设计如下方案：

#### A. 数据库变更设计 (Schema Changes)

1. **修改 `asp_device_models` 表 (转移权益持有者)**
    - **新增**: `benefit_expire_at` (datetime) - 记录该 Model 的权益过期时间。
    - **保留/确认**: `client_benefit_id` - 记录当前生效的权益模板ID。
    - **数据迁移**: 需要将 `Client` 表上的过期时间数据迁移到该 Client 下属的所有 `DeviceModel` 上（或者根据具体业务规则分配）。
    - **删除/废弃**: `Client` 表上的 `DefaultBenefitID`, `BenefitExpireAt` 等字段（迁移完成后）。

2. **新增 `asp_recharge_records` 表 (充值流水)**
    - **用途**: 记录每次充值/续期行为。
    - **字段建议**:
        - `id`: PK
        - `device_model_id`: FK -> `asp_device_models.id` (充值对象)
        - `client_benefit_id`: FK -> `asp_client_benefits.id` (充值时的权益快照)
        - `amount`: int64 (金额，分)
        - `duration_days`: int (增加的天数)
        - `transaction_id`: string (外部支付流水号，可选)
        - `operator_id`: string/uint (操作人，可选)
        - `created_at`: datetime (充值时间)
        - `remark`: string (备注)

#### B. 业务逻辑变更 (Business Logic)

1. **充值/续期接口**:
    - 动作：接收 `device_model_id` 和 `amount`/`duration`。
    - 事务操作：
        1. 插入一条 `asp_recharge_records` 记录。
        2. 更新 `asp_device_models` 的 `benefit_expire_at` = `max(now, current_expire_at) + duration`。

2. **有效期验证接口 (Validating Interface)**:
    - 新增接口 `CheckDeviceModelBenefitValidity(modelID)`。
    - 逻辑：读取 `DeviceModel` 的 `benefit_expire_at`，判断是否大于 `Now()`。

此方案符合“事实表追溯 + 状态表查询”的双层设计，既保证了审计合规，又保证了线上查询的高性能。
