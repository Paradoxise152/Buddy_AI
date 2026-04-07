# 计划：基于 GitHub Actions 的 CI/CD 流程

- 目标：为 Go 服务建立标准化 CI（格式/依赖/测试）与 CD（Docker 镜像构建与发布）流程。
- CI 设计：在 push/PR 时执行 `go mod tidy` 校验、`gofmt` 校验、`go vet` 与 `go test`，启用缓存并最小化权限。
- CD 设计：在 `main` 与版本 tag（如 `v1.2.3`）触发构建，使用 Buildx 多架构构建 Docker 镜像并推送至 GHCR。
- 安全与最佳实践：最小权限、并发控制、可追溯标签（branch/tag/sha）、缓存（GHA cache）。
- 交付物：新增 `.github/workflows/ci.yml` 与 `.github/workflows/cd.yml`，确保与 `deploy/Dockerfile` 对齐。
