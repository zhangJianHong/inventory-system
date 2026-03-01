# 📦 库存管理系统 (Inventory Management System)

一个功能完整的库存管理系统，采用 Go + Vue 3 技术栈构建，支持多仓库、多供应商的库存管理。

## ✨ 功能特性

- 🔐 **用户认证**：JWT令牌认证，支持用户注册登录
- 👥 **用户管理**：用户CRUD、角色管理、密码重置
- 📦 **商品管理**：商品信息CRUD，SKU管理，采购价/销售价
- 🏭 **库存管理**：实时库存查看，入库、出库、调拨、调整
- 📊 **出入库记录**：完整的库存流水记录，支持筛选查询
- 🏢 **仓库管理**：多仓库支持，仓库信息管理
- 🚚 **供应商管理**：供应商信息管理
- 📈 **数据统计**：Dashboard统计面板，库存预警
- 🎨 **现代化UI**：基于 Element Plus 的响应式界面

## 🛠️ 技术栈

### 后端
- **语言**：Go 1.21+
- **框架**：Gin Web Framework
- **ORM**：GORM
- **数据库**：PostgreSQL
- **认证**：JWT (golang-jwt/jwt/v5)
- **密码加密**：bcrypt

### 前端
- **框架**：Vue 3 + TypeScript
- **构建工具**：Vite
- **UI组件**：Element Plus
- **状态管理**：Pinia
- **路由**：Vue Router
- **HTTP客户端**：Axios
- **图标**：@element-plus/icons-vue

## 🚀 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+
- PostgreSQL 14+

### 1. 克隆项目

```bash
cd /home/zhangjh/work/code/golang/inventory-system
```

### 2. 配置数据库

编辑 `backend/cmd/server/main.go` 中的数据库连接：

```go
dsn := "postgresql://postgres:your_password@localhost:5432/inventory_system?sslmode=disable"
```

### 3. 启动后端

```bash
cd backend

# 下载依赖
go mod tidy

# 运行服务器
go run cmd/server/main.go
```

后端服务将在 `http://localhost:8080` 启动。

### 4. 启动前端

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端应用将在 `http://localhost:3000` 启动。

## 🔑 默认账号

```
用户名: admin
密码: admin123
```

## 📁 项目结构

```
inventory-system/
├── backend/                    # Go后端
│   ├── cmd/
│   │   └── server/main.go      # 后端入口
│   ├── internal/
│   │   ├── handlers/           # API处理器
│   │   │   ├── auth_handler.go # 认证处理
│   │   │   ├── product_handler.go
│   │   │   ├── inventory_handler.go
│   │   │   └── common_handler.go # 仓库/供应商
│   │   ├── middleware/         # 中间件
│   │   ├── models/             # 数据模型
│   │   └── services/           # 业务逻辑
│   ├── pkg/database/           # 数据库连接
│   ├── go.mod
│   └── go.sum
└── frontend/                   # Vue前端
    ├── src/
    │   ├── views/              # 页面组件
    │   │   ├── Login.vue       # 登录页
    │   │   ├── Layout.vue      # 布局
    │   │   ├── Dashboard.vue   # 首页
    │   │   ├── Products.vue    # 商品管理
    │   │   ├── Inventory.vue   # 库存管理
    │   │   ├── Transactions.vue # 出入库记录
    │   │   ├── Warehouses.vue  # 仓库管理
    │   │   ├── Suppliers.vue   # 供应商管理
    │   │   └── Users.vue       # 用户管理
    │   ├── api/                # API封装
    │   ├── stores/             # 状态管理
    │   ├── router/             # 路由配置
    │   └── utils/              # 工具函数
    ├── package.json
    └── vite.config.ts
```

## 🔌 API 文档

### 认证 `/api/v1/auth`
| 方法 | 端点 | 描述 |
|------|------|------|
| POST | `/login` | 用户登录 |
| POST | `/register` | 用户注册 |

### 用户管理 `/api/v1/users`
| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/users` | 获取用户列表 |
| GET | `/users/:id` | 获取用户详情 |
| POST | `/users` | 创建用户 |
| PUT | `/users/:id` | 更新用户 |
| PUT | `/users/:id/password` | 重置密码 |
| DELETE | `/users/:id` | 删除用户 |

### 商品管理 `/api/v1/products`
| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/products` | 获取商品列表 |
| GET | `/products/:id` | 获取商品详情 |
| POST | `/products` | 创建商品 |
| PUT | `/products/:id` | 更新商品 |
| DELETE | `/products/:id` | 删除商品 |

### 库存管理 `/api/v1/inventory`
| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/inventory` | 获取库存列表 |
| GET | `/inventory/transactions` | 获取出入库记录 |
| POST | `/inventory/in` | 商品入库 |
| POST | `/inventory/out` | 商品出库 |
| POST | `/inventory/adjust` | 库存调整 |
| POST | `/inventory/transfer` | 库存调拨 |

### 仓库管理 `/api/v1/warehouses`
| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/warehouses` | 获取仓库列表 |
| POST | `/warehouses` | 创建仓库 |
| PUT | `/warehouses/:id` | 更新仓库 |
| DELETE | `/warehouses/:id` | 删除仓库 |

### 供应商管理 `/api/v1/suppliers`
| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/suppliers` | 获取供应商列表 |
| POST | `/suppliers` | 创建供应商 |
| PUT | `/suppliers/:id` | 更新供应商 |
| DELETE | `/suppliers/:id` | 删除供应商 |

## 🗄️ 数据库模型

- **User** - 用户表
- **Product** - 商品表
- **Category** - 分类表
- **Warehouse** - 仓库表
- **Supplier** - 供应商表
- **Inventory** - 库存表
- **InventoryTransaction** - 出入库流水表

## 📱 功能截图

### Dashboard
- 统计卡片：商品、库存、仓库、供应商
- 库存预警：低于最小库存的商品提醒
- 仓库分布：各仓库库存统计
- 最近操作：最新出入库记录

### 库存管理
- 支持入库、出库、调拨、调整四种操作
- 实时库存数量显示
- 低库存高亮提示

## 🔐 安全特性

- JWT 用户认证
- bcrypt 密码加密
- API 路由权限保护
- SQL 注入防护 (GORM)
- CORS 跨域配置

## 📝 使用指南

1. **登录系统**：使用默认账号或注册新账号
2. **添加基础数据**：
   - 添加仓库信息
   - 添加供应商信息
   - 添加商品信息
3. **库存操作**：
   - 入库：选择商品、仓库、数量、供应商
   - 出库：选择商品、仓库、数量
   - 调拨：在不同仓库间转移库存
   - 调整：手动调整库存数量
4. **查看记录**：查看所有出入库流水记录
5. **用户管理**：管理系统用户和角色权限

## 🔧 开发计划

- [ ] 数据报表导出 (Excel/PDF)
- [ ] 库存预警邮件通知
- [ ] 批量导入商品
- [ ] 商品分类管理
- [ ] Docker 容器化部署
- [ ] 前端单元测试

---

**开发者**: zhangjh
**项目路径**: `/home/zhangjh/work/code/golang/inventory-system`
**创建时间**: 2026-02-28
**更新时间**: 2026-03-01
