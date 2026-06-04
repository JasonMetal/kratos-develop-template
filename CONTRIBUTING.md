# Contributing to Kratos Develop Template

欢迎贡献！我们接受各种形式的贡献，包括但不限于：

- 报告 Bug
- 提出功能建议
- 提交代码修复
- 改进文档

## 开发环境

```bash
# 1. 克隆项目
git clone https://github.com/YOUR_USERNAME/kratos-develop-template.git
cd kratos-develop-template

# 2. 安装依赖
go mod tidy

# 3. 安装工具链
make install
```

## 配置说明

复制示例配置并按需修改：

```bash
cp config/config.example.yaml config/config.yaml
# 编辑 config/config.yaml
```

## 代码规范

- 遵循 [Effective Go](https://go.dev/doc/effective_go)
- 使用 `go fmt` 格式化代码
- 提交前运行 `go vet ./...`
- 新功能需附带单元测试

## 提交 PR

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交变更 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

## 许可证

本项目采用 MIT 许可证。提交代码即表示您同意将代码纳入 MIT 许可证下的项目中。
