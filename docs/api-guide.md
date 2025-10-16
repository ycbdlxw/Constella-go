# Go API 设计指南

本指南旨在为使用 Go 和 Gin 框架构建的 RESTful API 提供一套标准和最佳实践。遵循这些指南将有助于确保您的 API 清晰、一致且易于使用。

## 🏛️ 目录

- [Go API 设计指南](#go-api-设计指南)
  - [🏛️ 目录](#️-目录)
  - [1. API 设计原则](#1-api-设计原则)
  - [2. URL 结构](#2-url-结构)
  - [3. HTTP 方法](#3-http-方法)
  - [4. 请求与响应格式](#4-请求与响应格式)
    - [4.1. 成功的响应](#41-成功的响应)
    - [4.2. 错误的响应](#42-错误的响应)
  - [5. API 文档 (Swagger)](#5-api-文档-swagger)
    - [5.1. 安装 Swag](#51-安装-swag)
    - [5.2. 在代码中添加注释](#52-在代码中添加注释)
    - [5.3. 生成并托管文档](#53-生成并托管文档)

---

## 1. API 设计原则

*   **简洁性**: API 应该是直观和易于理解的。
*   **一致性**: 在整个 API 中使用一致的命名约定、URL 结构和数据格式。
*   **可预测性**: API 的行为应该是可预测的，避免意外的副作用。
*   **面向资源**: 将您的 API 设计为围绕资源（例如，用户、产品）的集合。

## 2. URL 结构

*   **使用名词而非动词**: URL 应该代表资源，因此请使用名词。
    *   **推荐**: `/users`, `/users/123`
    *   **不推荐**: `/getUsers`, `/getUserById/123`
*   **使用复数形式**: 资源名称应使用复数形式。
*   **使用 kebab-case (短横线分隔命名)**: 对于多词资源名称，请使用短横线。
    *   **推荐**: `/user-profiles`
    *   **不推荐**: `/user_profiles`, `/userProfiles`

## 3. HTTP 方法

正确使用 HTTP 方法来表示对资源的操作：

*   `GET`: 检索资源或资源集合。
*   `POST`: 创建一个新资源。
*   `PUT`: 完全替换一个现有资源。
*   `PATCH`: 部分更新一个现有资源。
*   `DELETE`: 删除一个资源。

## 4. 请求与响应格式

所有 API 的请求和响应主体都应使用 JSON 格式。

### 4.1. 成功的响应

对于成功的请求，返回相应的状态码 (例如，`200 OK`, `201 Created`) 和请求的数据。

```json
{
  "data": {
    "id": 123,
    "name": "John Doe",
    "email": "john.doe@example.com"
  }
}
```

### 4.2. 错误的响应

对于错误的请求，返回一个标准的错误响应格式：

```json
{
  "error": {
    "code": 400,
    "message": "Invalid email address"
  }
}
```

## 5. API 文档 (Swagger)

我们推荐使用 [swaggo/swag](https://github.com/swaggo/swag) 来自动生成 Swagger/OpenAPI 文档。

### 5.1. 安装 Swag

```bash
go get -u github.com/swaggo/swag/cmd/swag
go get -u github.com/swaggo/gin-swagger
```

### 5.2. 在代码中添加注释

在您的 `main.go` 和 `handler` 文件中添加特殊的注释，以描述您的 API。

```go
// @title           MyApp API
// @version         1.0
// @description     This is the API for MyApp.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1
func main() { ... }

// GetUser             godoc
// @Summary      Get a user
// @Description  get user by ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  models.User
// @Failure      400  {object}  httputil.HTTPError
// @Failure      404  {object}  httputil.HTTPError
// @Failure      500  {object}  httputil.HTTPError
// @Router       /users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) { ... }
```

### 5.3. 生成并托管文档

1.  **生成文档**: 在项目根目录运行 `swag init`。
2.  **托管文档**: 在您的 `main.go` 中添加以下代码来托管生成的 Swagger UI：

```go
import (
    "github.com/swaggo/gin-swagger"
    "github.com/swaggo/files" // swagger embed files
    docs "myapp/docs" // swag init generates this package
)

func main() {
    // ... (之前的代码)

    // API 文档路由
    docs.SwaggerInfo.BasePath = "/api/v1"
    v1 := r.Group("/api/v1")
    {
        users := v1.Group("/users")
        {
            users.GET("/:id", userHandler.GetUser)
            users.POST("", userHandler.CreateUser)
        }
    }
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    r.Run(cfg.Server.Port)
}
```
