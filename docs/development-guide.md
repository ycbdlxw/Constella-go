# Go 语言开发指南

本文档旨在为使用 Go 语言开发企业级应用平台提供指导。它将涵盖项目架构、核心概念、开发工作流程以及如何将现有 .NET 项目的功能迁移到 Go 语言实现。

## 🏛️ 目录

- [Go 语言开发指南](#go-语言开发指南)
  - [🏛️ 目录](#️-目录)
  - [✨ 核心特性 (Go 版本)](#-核心特性-go-版本)
  - [🚀 Go 开发环境快速入门](#-go-开发环境快速入门)
  - [📚 Go 语言架构](#-go-语言架构)
  - [🔄 依赖项映射](#-依赖项映射)
  - [🗃️ 数据库迁移](#-数据库迁移)
  - [💾 数据访问层 (Repository)](#-数据访问层-repository)
  - [⚙️ 配置管理](#️-配置管理)

---

## ✨ 核心特性 (Go 版本)

(内容省略)

---

## 🚀 Go 开发环境快速入门

(内容省略)

---

## 📚 Go 语言架构

(内容省略)

---

## 🔄 依赖项映射

(内容省略)

---

## 🗃️ 数据库迁移

(内容省略)

---

## 💾 数据访问层 (Repository)

(内容省略)

---

## ⚙️ 配置管理

在 Go 应用程序中，管理配置（例如数据库连接字符串、服务器端口等）是一个常见的需求。我们推荐使用 [Viper](https://github.com/spf13/viper) 库，它提供了强大的功能来处理复杂的配置需求。

### 1. 安装 Viper

首先，将 Viper 添加到您的项目中：

```bash
go get -u github.com/spf13/viper
```

### 2. 创建配置文件

在项目根目录下创建一个 `config.yaml` 文件：

```yaml
server:
  port: ":8080"
database:
  source: "./data/myapp.db"
```

### 3. 定义配置结构体

在 `internal/config/config.go` 中，定义一个结构体来映射您的配置：

```go
package config

// Config 存储了应用程序的所有配置
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
}

// ServerConfig 存储服务器相关的配置
type ServerConfig struct {
    Port string `mapstructure:"port"`
}

// DatabaseConfig 存储数据库相关的配置
type DatabaseConfig struct {
    Source string `mapstructure:"source"`
}
```

### 4. 加载配置

创建一个函数来加载和解析配置文件：

```go
package config

import (
    "github.com/spf13/viper"
)

// LoadConfig 加载并解析配置文件
func LoadConfig() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath(".")

    if err := viper.ReadInConfig(); err != nil {
        return nil, err
    }

    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, err
    }

    return &config, nil
}
```

### 5. 在 `main.go` 中使用配置

最后，更新您的 `main.go` 文件，以在启动时加载配置，并将其用于配置数据库连接和服务器地址。

```go
package main

import (
    "database/sql"
    "fmt"
    "log"

    "github.com/gin-gonic/gin"
    _ "github.com/mattn/go-sqlite3"

    "myapp/internal/config"
    "myapp/internal/handler"
    "myapp/internal/repository"
)

func main() {
    // 加载配置
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // 初始化数据库
    db, err := sql.Open("sqlite3", cfg.Database.Source)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // 创建 Repository
    userRepo := repository.NewUserRepository(db)

    // 创建 Handler
    userHandler := handler.NewUserHandler(userRepo)

    // 创建 Gin 引擎并设置路由
    r := gin.Default()
    r.GET("/users/:id", userHandler.GetUser)
    r.POST("/users", userHandler.CreateUser)

    // 启动服务器
    r.Run(cfg.Server.Port)
}
```
