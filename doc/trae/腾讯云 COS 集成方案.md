我已对项目结构进行了全面分析，制定了遵循项目现有架构（Config -> Initialize -> Global -> Service）的腾讯云 COS 集成方案。

### 1. 配置层 (Configuration)
在 `internal/config/config.go` 中扩展配置结构体，支持 COS 相关参数。
- **文件**: `internal/config/config.go`
- **变更**: 新增 `COS` 结构体，包含 `Region`, `Bucket`, `SecretID`, `SecretKey`, `BaseURL` 等字段。

### 2. 核心封装层 (Package)
在 `pkg` 目录下封装腾讯云 COS 的底层操作，隔离第三方 SDK 依赖。
- **文件**: `pkg/cos/client.go`
- **功能**:
  - `NewClient`: 初始化 COS 客户端。
  - `UploadFile`: 封装文件上传逻辑（支持 `io.Reader`）。
  - `DeleteFile`: 封装文件删除逻辑。
  - `GetFileURL`: 生成访问链接。

### 3. 全局实例 (Global)
在全局变量中持有 COS 客户端实例，方便各层调用。
- **文件**: `internal/global/global.go`
- **变更**: 新增 `COS` 变量，类型为 `*cos.Client` (或封装后的接口)。

### 4. 初始化层 (Initialization)
实现 COS 的初始化逻辑，并在服务启动时加载。
- **文件**: `internal/initialize/cos.go`
- **功能**: 读取全局配置，调用 `pkg/cos` 创建客户端，并赋值给 `global.COS`。
- **文件**: `internal/initialize/enter.go`
- **变更**: 在 `StartServer` 函数中添加 `COS()` 初始化调用。

### 5. 依赖管理
- 添加 `github.com/tencentyun/cos-go-sdk-v5` 依赖。

### 6. 配置文件
- **文件**: `config.yaml`
- **变更**: 添加 `cos` 配置占位符。

---

**确认执行后，我将按顺序执行上述变更。**