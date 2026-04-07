I have analyzed the foreign key constraint error. The issue is a mismatch between the database schema (using `asp_device_types`) and the GORM model definition (using `asp_device_models`).

# Implementation Plan

## 1. Fix Model Definition (`internal/model/manage/device_extra.go`)

* **Action**: Update the `DeviceExtra` struct to explicitly point the foreign key to the `asp_device_models` table.

* **Detail**: The `DeviceTypeID` field currently references `DeviceModel`. The `DeviceModel` struct correctly specifies `TableName() string { return "asp_device_models" }`. GORM should handle this if the constraint name is updated or if we specify the constraint name manually to override the old one. However, the safest bet to fix the *existing* DB mismatch is to drop the old constraint and let GORM (or manual SQL) establish the correct one.

## 2. SQL Migration Script

* **Action**: Create a SQL script to drop the incorrect foreign key and add the correct one.

* **Content**:

  ```sql
  -- Drop the old incorrect foreign key
  ALTER TABLE asp_device_extras DROP FOREIGN KEY fk_asp_device_extras_device_type;

  -- Add the new correct foreign key referencing asp_device_models
  ALTER TABLE asp_device_extras ADD CONSTRAINT fk_asp_device_extras_device_type 
  FOREIGN KEY (device_type_id) REFERENCES asp_device_models(id);
  ```

（已经执行了，现在的表是长这样：CREATE TABLE \`asp\_device\_extras\` (

&#x20; \`id\` bigint unsigned NOT NULL AUTO\_INCREMENT,

&#x20; \`created\_at\` datetime(3) DEFAULT NULL,

&#x20; \`updated\_at\` datetime(3) DEFAULT NULL,

&#x20; \`deleted\_at\` datetime(3) DEFAULT NULL,

&#x20; \`device\_type\_id\` bigint unsigned NOT NULL COMMENT '设备类型ID',

&#x20; \`device\_id\` varchar(32) NOT NULL COMMENT '设备ID',

&#x20; \`sn\` varchar(100) DEFAULT NULL COMMENT '设备序列号',

&#x20; \`enabled\` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否启用',

&#x20; \`extra\` text COMMENT '额外信息（暂时）',

&#x20; \`is\_activated\` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否激活',

&#x20; PRIMARY KEY (\`id\`),

&#x20; KEY \`idx\_asp\_device\_extras\_deleted\_at\` (\`deleted\_at\`),

&#x20; KEY \`fk\_asp\_device\_extras\_device\` (\`device\_id\`),

&#x20; KEY \`fk\_asp\_device\_extras\_device\_type\` (\`device\_type\_id\`),

&#x20; CONSTRAINT \`fk\_asp\_device\_extras\_device\` FOREIGN KEY (\`device\_id\`) REFERENCES \`ai\_device\` (\`id\`)

) ENGINE=InnoDB AUTO\_INCREMENT=25 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4\_0900\_ai\_ci;）

## 3. Semantic Error Handling

* **Action**: Add `ErrDeviceModelNotFound` to `internal/service/manage/errors.go`.

* **Action**: Update `internal/service/manage/device_manage_service.go` to check for the existence of `DeviceModelID` (DeviceModel) before creating a device, returning `ErrDeviceModelNotFound` if it doesn't exist. This prevents the FK error from reaching the DB layer in most cases.

## 4. Handler Update

* **Action**: Ensure the handler returns the semantic error message to the frontend. (This is already handled by the generic error return in the handler, but adding the specific error type ensures clarity).

# Verification

* The user can run the SQL script to fix the database.

* The code changes ensure future consistency and better error reporting.

