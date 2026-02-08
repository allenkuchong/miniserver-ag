# AGENTS.md

本文件为自主编码代理（agentic coding agents）提供在 miniserver-ag 仓库中工作的指南。

## 构建与测试命令

### 构建命令
- `make build` - 构建二进制文件（使用 GoFrame CLI）
- `make up` - 升级 GoFrame 框架和 CLI 工具到最新版本

### 代码生成命令
- `make ctrl` - 根据 API 定义生成 Controller 和 SDK
- `make dao` - 生成 DAO/DO/Entity 文件（基于数据库表结构）
- `make service` - 生成 Service 接口文件
- `make enums` - 解析 Go 文件并生成枚举文件
- `make pb` - 解析 protobuf 文件并生成 Go 文件
- `make pbentity` - 为数据库表生成 protobuf 文件

### 测试命令
- `go test ./...` - 运行所有测试
- `go test -v ./...` - 详细输出模式运行所有测试
- `go test ./path/to/package` - 运行特定包的测试
- `go test -run TestFunctionName -v ./path/to/package` - 运行单个测试函数
- `go test -count=1 ./...` - 跳过测试缓存，强制重新运行

### 代码格式化
- `go fmt ./...` - 格式化所有 Go 文件
- `gofmt -w .` - 使用 gofmt 工具格式化（可选）

### Docker 与部署
- `make image` - 构建 Docker 镜像（自动打标签）
- `make image.push` - 构建并推送 Docker 镜像
- `make deploy` - 部署到当前 kubectl 环境

## 代码风格指南

### 项目架构
本项目基于 GoFrame v2.5.2 框架，采用标准的分层架构：

```
api/                 # API 接口定义（契约层）
  hello/v1/         # 按版本组织的 API 定义
internal/            # 内部实现
  cmd/              # 命令行入口和服务器配置
  controller/       # HTTP 控制器（处理请求）
  logic/            # 业务逻辑层
  service/          # 服务接口定义
  dao/              # 数据访问对象（自动生成）
  do/               # 数据对象（自动生成）
  entity/           # 数据库实体（自动生成）
  model/            # 模型定义
  consts/           # 常量定义
  packed/           # 资源打包
manifest/            # 部署配置（Docker、Kubernetes、i18n 等）
resource/            # 静态资源（public、template）
hack/                # 构建脚本和配置
```

### 导入顺序与组织
遵循 Go 标准导入顺序：
1. 标准库导入
2. 第三方库导入（按字母顺序）
3. 本地模块导入（按字母顺序）

示例：
```go
import (
    "context"
    "fmt"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"

    "miniserver-ag/api/hello/v1"
    "miniserver-ag/internal/consts"
)
```

### 类型系统与命名约定
- **包名**：全部小写，无下划线或大写字母（如 `hello`, `cmd`, `controller`）
- **接口定义**：以 `I` 开头，版本后缀（如 `IHelloV1`）
- **控制器**：`ControllerV1` 结构体，使用 `NewV1()` 构造函数
- **函数/方法**：使用驼峰命名，导出的首字母大写
- **常量**：大写驼峰（如 `MaxRetry`）或下划线大写（根据用途）
- **私有成员**：小写字母开头
- **类型别名**：尽量使用明确的类型定义

### API 定义规范
使用 `g.Meta` 结构体标签定义路由信息：

```go
type HelloReq struct {
    g.Meta path:"/hello" tags:"Hello" method:"get" summary:"API 描述"
    Name   string `json:"name" v:"required#请输入名称"`
}

type HelloRes struct {
    g.Meta mime:"application/json" example:"响应示例"
    Message string `json:"message"`
}
```

### 错误处理
- 直接返回错误，不要 panic
- 使用 GoFrame 的 `g.Log()` 记录错误日志
- 业务错误可以返回自定义错误，但要保持一致
- 示例：
```go
func (c *ControllerV1) Hello(ctx context.Context, req *v1.HelloReq) (res *v1.HelloRes, err error) {
    g.Log().Infof(ctx, "处理 Hello 请求: %v", req)
    // 业务逻辑
    return res, nil
}
```

### 自动生成文件警告
以下文件由 GoFrame CLI 工具自动生成和维护，**请勿手动编辑**：
- `internal/controller/*/*_new.go` - 控制器接口实现
- `api/*/*.go` - API 接口定义
- `internal/dao/*.go` - DAO 文件
- `internal/do/*.go` - 数据对象文件
- `internal/entity/*.go` - 实体文件

这些文件头部包含标记：
```go
// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================
```

### HTTP 服务器配置
使用 GoFrame 的 `g.Server()` 创建服务器：

```go
s := g.Server()
s.Group("/", func(group *ghttp.RouterGroup) {
    group.Middleware(ghttp.MiddlewareHandlerResponse)
    group.Bind(
        hello.NewV1(),
    )
})
s.Run()
```

### 配置管理
- 开发配置：`hack/config.yaml`（用于代码生成，包含数据库连接）
- 部署配置：`manifest/config/config.yaml`（**不提交到 Git**，见 .gitignore）
- 配置敏感信息：使用环境变量或配置文件（不要硬编码）

### 分层调用原则
遵循以下调用顺序：
```
Request → Controller → Logic → Service Interface → DAO → Database
```

- **Controller**：处理 HTTP 请求，参数验证，调用 Logic
- **Logic**：业务逻辑实现，可复用的业务操作
- **Service**：服务接口定义（跨模块调用接口）
- **DAO**：数据库操作，数据访问层

### 代码格式化
- 使用 `go fmt ./...` 自动格式化代码
- 遵循 Go 标准格式规范（tab 缩进，大括号位置等）
- 避免不必要的空行，保持代码紧凑

### Git 提交规范
- 提交前确保代码已格式化
- 运行测试确保通过
- 不要提交以下文件（已在 .gitignore 中配置）：
  - 二进制文件：`main`, `main.exe`, `bin/`
  - 输出目录：`output/`, `manifest/output/`
  - 临时文件：`temp/`, `temp.yaml`, `gf`
  - 配置文件：`**/config/config.yaml`
  - IDE 配置：`.vscode/`, `.idea/`, `.DS_Store`

### 数据库操作
- 配置数据库连接在 `hack/config.yaml`
- 使用 `make dao` 生成 DAO 文件
- 数据库表变更后重新运行 `make dao`

### 资源管理
- 静态资源：`resource/public/`
- 模板文件：`resource/template/`
- 资源打包：`internal/packed/`（使用 GoFrame 资源管理）

### GoFrame CLI 工具
- 确保 `gf` 命令已安装：`gf -v`
- 如未安装，运行 `make cli` 自动安装
- 更多命令：`gf help`

### 性能优化建议
- 使用 GoFrame 连接池管理数据库连接
- 合理使用缓存（g.Cache）
- 避免在循环中创建大量对象
- 使用 context 控制请求超时

### 安全最佳实践
- 不要在代码中硬编码敏感信息（密码、密钥等）
- 使用 `g.Crypto` 加密敏感数据
- 输入验证使用 `v:` 标签定义验证规则
- SQL 注入防护：使用 DAO 参数化查询

## 项目信息
- **框架**：GoFrame v2.5.2
- **Go 版本**：1.18+
- **模块名**：miniserver-ag
- **项目文档**：https://goframe.org/pages/viewpage.action?pageId=1114399
