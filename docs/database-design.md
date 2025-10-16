# Go 数据库设计

本指南详细描述了 Go 应用程序的数据库结构，包括表、列和它们之间的关系。该设计旨在支持一个可配置的、数据驱动的系统。

## 🏛️ 目录

- [Go 数据库设计](#go-数据库设计)
  - [🏛️ 目录](#️-目录)
  - [1. 概述](#1-概述)
  - [2. 表定义](#2-表定义)
    - [2.1. `table_attribute`](#21-table_attribute)
    - [2.2. `column_attribute`](#22-column_attribute)
    - [2.3. `column_check_property`](#23-column_check_property)
    - [2.4. `plugin_config`](#24-plugin_config)
    - [2.5. `sys_dictionary`](#25-sys_dictionary)
    - [2.6. `sys_user`](#26-sys_user)
    - [2.7. `sys_user_role`](#27-sys_user_role)
    - [2.8. `sys_organization`](#28-sys_organization)
  - [3. 关系图 (ERD)](#3-关系图-erd)

---

## 1. 概述

数据库是系统的核心，用于存储定义应用程序行为的元数据，以及用户和系统数据。该架构的核心是 `table_attribute` 和 `column_attribute` 表，它们允许动态定义数据模型和 UI 行为。

## 2. 表定义

### 2.1. `table_attribute`

此表存储了系统中每个逻辑数据表（或视图）的高级元数据。

| 列名 | 数据类型 | 约束 | 描述 |
| :--- | :--- | :--- | :--- |
| `tableName` | TEXT | | 表的逻辑名称。 |
| `dbtable` | TEXT | PRIMARY KEY | 数据库中对应的物理表或视图名。 |
| `sort` | TEXT | | 默认的排序列。 |
| `functions` | TEXT | | 与该表相关联的可用功能。 |
| `groupby` | TEXT | | 默认的分组列。 |
| `tableKey` | TEXT | | 表的主键列。 |
| `pageTitle` | TEXT | | 在 UI 中显示的页面标题。 |
| `joinStr` | TEXT | | 用于构建复杂查询的 SQL JOIN 语句。 |
| `definColumns` | TEXT | | 定义的列。 |

### 2.2. `column_attribute`

此表定义了每个数据表中每个字段的属性，控制其在 UI 中的显示和行为。

| 列名 | 数据类型 | 约束 | 描述 |
| :--- | :--- | :--- | :--- |
| `id` | INTEGER | PRIMARY KEY | 唯一标识符。 |
| `dbTableName` | TEXT | NOT NULL | 关联的物理表名 (`table_attribute.dbtable`)。 |
| `name` | TEXT | NOT NULL | 数据库中的列名。 |
| `pagename` | TEXT | | 在 UI 中显示的名称。 |
| `IsShowInList` | INTEGER | | 是否在列表视图中显示。 |
| `searchFlag` | INTEGER | | 是否可作为搜索字段。 |
| `editFlag` | INTEGER | | 是否可编辑。 |
| `showType` | TEXT | | UI 中的显示类型 (例如, `text`, `dropdown`)。 |
| `queryType` | TEXT | | 查询时使用的操作符 (例如, `EQ`, `LIKE`)。 |
| `IsRequired` | INTEGER | | 是否为必填字段。 |

### 2.3. `column_check_property`

此表定义了应用于特定列的验证规则。

| 列名 | 数据类型 | 约束 | 描述 |
| :--- | :--- | :--- | :--- |
| `id` | INTEGER | PRIMARY KEY | 唯一标识符。 |
| `check_table` | TEXT | NOT NULL | 要检查的表。 |
| `target_table` | TEXT | NOT NULL | 检查的目标表。 |
| `check_column` | TEXT | NOT NULL | 要检查的列。 |
| `check_mode` | TEXT | NOT NULL | 验证模式 (例如, `exists`, `unique`)。 |
| `errorMsg` | TEXT | NOT NULL | 验证失败时显示的错误消息。 |

### 2.4. `plugin_config`

此表存储了系统中所有可用插件的配置。

| 列名 | 数据类型 | 约束 | 描述 |
| :--- | :--- | :--- | :--- |
| `id` | INTEGER | PRIMARY KEY | 唯一标识符。 |
| `plugin_name` | TEXT | NOT NULL, UNIQUE | 插件的唯一名称。 |
| `class_name` | TEXT | NOT NULL | 实现插件逻辑的类或结构体名。 |
| `is_active` | INTEGER | | 插件是否激活。 |

### 2.5. `sys_dictionary`

一个通用的键值存储，用于存储系统范围的配置或数据。

| 列名 | 数据类型 | 约束 | 描述 |
| :--- | :--- | :--- | :--- |
| `id` | INTEGER | PRIMARY KEY | 唯一标识符。 |
| `dict_name` | TEXT | NOT NULL | 字典名称。 |
| `keyword` | TEXT | NOT NULL | 键。 |
| `category` | TEXT | NOT NULL | 分类。 |
| `extra` | TEXT | | 额外的 JSON 数据。 |

### 2.6. `sys_user`

存储用户账户信息。

| 列名 | 数据类型 | 约束 | 描述 |
| :--- | :--- | :--- | :--- |
| `id` | INTEGER | PRIMARY KEY | 唯一标识符。 |
| `username` | TEXT | NOT NULL, UNIQUE | 用户名。 |
| `password` | TEXT | NOT NULL | 加密后的密码。 |
| `real_name` | TEXT | | 真实姓名。 |
| `status` | INTEGER | | 账户状态 (1: 激活, 0: 禁用)。 |

### 2.7. `sys_user_role`

将用户与角色关联起来。

| 列名 | 数据类型 | 约束 | 描述 |
| :--- | :--- | :--- | :--- |
| `id` | INTEGER | PRIMARY KEY | 唯一标识符。 |
| `user_id` | INTEGER | NOT NULL, FOREIGN KEY | 关联到 `sys_user.id`。 |
| `role_code` | TEXT | NOT NULL | 角色代码。 |

### 2.8. `sys_organization`

存储组织结构信息。

| 列名 | 数据类型 | 约束 | 描述 |
| :--- | :--- | :--- | :--- |
| `id` | INTEGER | PRIMARY KEY | 唯一标识符。 |
| `org_name` | TEXT | NOT NULL | 组织名称。 |
| `parent_id` | INTEGER | FOREIGN KEY | 关联到 `sys_organization.id`，形成层级结构。 |

---

## 3. 关系图 (ERD)

一个简化的实体关系图如下：

```mermaid
erDiagram
    sys_user ||--o{ sys_user_role : has
    sys_organization ||--o{ sys_user : has
    sys_organization ||--o{ sys_organization : is_child_of
    table_attribute ||--o{ column_attribute : has
```
