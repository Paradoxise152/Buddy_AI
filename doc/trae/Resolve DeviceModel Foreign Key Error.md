解决 `/manage/client/device-model/create` 接口的 `Error 1452` 外键约束错误，并将校验逻辑移至业务层。

### 1. 数据库变更 (由用户执行)

请执行以下 SQL 手动移除外键约束：

```sql
-- 删除 asp_device_models 表中对 default_agent_id 的外键约束
ALTER TABLE `asp_device_models` DROP FOREIGN KEY `fk_asp_device_models_default_agent`;
```

### mysql> ALTER TABLE `asp_device_models` DROP FOREIGN KEY `fk_asp_device_models_default_agent`;&#xA;Query OK, 0 rows affected (0.08 sec)&#xA;Records: 0 Duplicates: 0 Warnings: 0 当前表： &#x20;

\| asp\_device\_models | CREATE TABLE \`asp\_device\_models\` (

  \`id\` bigint unsigned NOT NULL AUTO\_INCREMENT,

  \`created\_at\` datetime(3) DEFAULT NULL,

  \`updated\_at\` datetime(3) DEFAULT NULL,

  \`deleted\_at\` datetime(3) DEFAULT NULL,

  \`name\` varchar(100) NOT NULL COMMENT '??????',

  \`brand\_id\` bigint unsigned NOT NULL COMMENT '??ID',

  \`board\` varchar(50) DEFAULT NULL COMMENT '??????',

  \`status\` tinyint(1) DEFAULT '1' COMMENT '???0?? 1??',

  \`default\_agent\_id\` varchar(32) NOT NULL COMMENT '?????ID',

  \`client\_benefit\_id\` bigint unsigned NOT NULL COMMENT '????ID',

  PRIMARY KEY (\`id\`),

  KEY \`idx\_asp\_device\_models\_deleted\_at\` (\`deleted\_at\`),

  KEY \`idx\_asp\_device\_models\_name\` (\`name\`),

  KEY \`idx\_device\_model\_status\` (\`status\`),

  KEY \`fk\_asp\_device\_models\_brand\` (\`brand\_id\`),

  KEY \`fk\_asp\_device\_models\_default\_agent\` (\`default\_agent\_id\`)

) ENGINE=InnoDB AUTO\_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4\_0900\_ai\_ci | 现在这个表呢\
2\. 代码变更 (我来执行)

#### 2.1 修改 GORM 模型

**文件**: [device\_model.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/model/manage/device_model.go)

* 修改 `DefaultAgent` 字段的标签，添加 `constraint:-`，防止 GORM 自动创建外键。

#### 2.2 增强 Service 层校验

**文件**: [client\_device\_model\_service.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/service/manage/client_device_model_service.go)

* 在 `ClientDeviceModelService` 结构体中注入 `AgentRepo`。

* 在 `Create` 和 `Update` 方法中，如果传入了 `DefaultAgentID`，则调用 `agentRepo.GetByID` 检查该 Agent 是否存在。如果不存在，返回友好的错误信息。

#### 2.3 更新依赖注入

**文件**: [device\_model.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/router/manage/device_model.go)

* 在路由初始化时，实例化 `AgentRepo` 并将其传递给 `NewClientDeviceModelService`。

### 总结

这个方案将原本由数据库硬性拦截的错误，转变为由业务代码控制的校验逻辑，不仅解决了报错问题，也让错误提示更加友好和可控。
