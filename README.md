# CommunityNexus - 小区物业管理系统

一个功能完善的小区物业管理系统，基于React + Go + PostgreSQL技术栈开发。

## 项目概述

本项目是一个现代化的小区物业管理系统，旨在为小区提供全方位的物业管理服务，包括业主信息管理、物业费收缴、报修管理、投诉建议、访客登记、车位管理、公告通知等核心功能。

### 技术栈

- **前端**: React 18 + TypeScript
- **后端**: Go 1.22 + Gin
- **数据库**: PostgreSQL 16
- **容器化**: Docker + Docker Compose

### 用户角色

- **业主**: 查询个人信息、缴纳物业费、提交报修、投诉建议、查看公告
- **物业管理员**: 系统管理、用户管理、数据统计
- **保安**: 访客登记、安全管理
- **保洁**: 任务管理、工作记录
- **维修工**: 报修处理、工单管理

## 项目结构

```
CommunityNexus/
├── backend/                    # 后端Go项目
│   ├── cmd/                # 应用入口
│   ├── internal/           # 内部代码
│   │   ├── config/        # 配置
│   │   ├── handler/       # 处理器
│   │   ├── middleware/    # 中间件
│   │   ├── model/          # 数据模型
│   │   ├── repository/    # 数据访问
│   │   ├── router/         # 路由
│   │   └── service/       # 业务逻辑
│   ├── pkg/                # 公共包
│   └── Dockerfile
├── frontend/                 # 前端React项目
│   ├── public/
│   ├── src/
│   │   ├── components/  # 组件
│   │   ├── pages/        # 页面
│   │   ├── services/    # API服务
│   │   ├── hooks/        # 自定义Hooks
│   │   ├── utils/         # 工具函数
│   │   └── assets/      # 静态资源
│   └── Dockerfile
├── docker/                   # Docker配置
│   ├── init.sql          # 数据库初始化
│   └── nginx.conf       # Nginx配置
├── docker-compose.yml
└── README.md
```

## 快速开始

### 前置要求

- Docker 20.10+
- Docker Compose 2.0+
- Go 1.22+ (开发环境)
- Node.js 18+ (开发环境)

### 使用 Docker 一键启动

```bash
# 克隆项目
cd CommunityNexus

# 构建并启动所有服务
docker compose up -d --build

# 查看服务状态
docker compose ps

# 查看日志
docker compose logs -f
```

### 访问地址

启动后访问：
- **前端应用**: http://localhost:8085
- **后端API**: http://localhost:8080
- **数据库**: localhost:5432 (用户名: postgres, 密码: postgres)

### 手动启动（开发环境）

#### 后端

```bash
cd backend

# 安装依赖
go mod download

# 运行
go run cmd/main.go
```

#### 前端

```bash
cd frontend

# 安装依赖
npm install

# 运行开发服务器
npm start
```

## 核心功能模块

### 1. 业主信息管理
- 业主信息增删改查
- 房屋信息管理
- 家庭成员管理
- 联系人管理

### 2. 物业费收缴
- 物业费查询
- 物业费缴纳记录
- 欠费提醒
- 支付记录

### 3. 报修管理
- 报修申请
- 工单分配
- 维修进度跟踪
- 评价反馈

### 4. 投诉建议
- 投诉提交
- 建议反馈
- 处理进度
- 历史记录

### 5. 访客登记
- 访客信息登记
- 访客审批
- 进出记录
- 历史查询

### 6. 车位管理
- 车位信息
- 车位分配
- 车位租赁
- 停车记录

### 7. 公告通知
- 公告发布
- 通知推送
- 已读标记
- 历史公告

## API 文档

### 基础URL: `http://localhost:8080/api`

#### 认证接口

- `POST /auth/login` - 用户登录
- `POST /auth/register` - 用户注册
- `POST /auth/refresh` - 刷新Token
- `POST /auth/logout` - 用户登出

#### 业主接口

- `GET /owners` - 获取业主列表
- `GET /owners/:id` - 获取业主详情
- `POST /owners` - 创建业主
- `PUT /owners/:id` - 更新业主
- `DELETE /owners/:id` - 删除业主

#### 物业费接口

- `GET /fees` - 获取物业费列表
- `GET /fees/:id` - 获取物业费详情
- `POST /fees` - 创建物业费记录
- `PUT /fees/:id` - 更新物业费
- `POST /fees/:id/pay` - 缴纳物业费

#### 报修接口

- `GET /repairs` - 获取报修列表
- `GET /repairs/:id` - 获取报修详情
- `POST /repairs` - 创建报修
- `PUT /repairs/:id` - 更新报修
- `POST /repairs/:id/assign` - 分配工单
- `POST /repairs/:id/complete` - 完成报修

#### 投诉建议接口

- `GET /complaints` - 获取投诉建议列表
- `GET /complaints/:id` - 获取投诉建议详情
- `POST /complaints` - 创建投诉建议
- `PUT /complaints/:id` - 更新投诉建议
- `POST /complaints/:id/respond` - 回复投诉建议

#### 访客接口

- `GET /visitors` - 获取访客列表
- `GET /visitors/:id` - 获取访客详情
- `POST /visitors` - 创建访客登记
- `PUT /visitors/:id` - 更新访客信息
- `POST /visitors/:id/checkin` - 访客签到
- `POST /visitors/:id/checkout` - 访客签出

#### 车位接口

- `GET /parking` - 获取车位列表
- `GET /parking/:id` - 获取车位详情
- `POST /parking` - 创建车位
- `PUT /parking/:id` - 更新车位
- `POST /parking/:id/assign` - 分配车位
- `POST /parking/:id/release` - 释放车位

#### 公告接口

- `GET /notices` - 获取公告列表
- `GET /notices/:id` - 获取公告详情
- `POST /notices` - 创建公告
- `PUT /notices/:id` - 更新公告
- `DELETE /notices/:id` - 删除公告

## 配置说明

### 环境变量

#### 后端环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| DB_HOST | 数据库主机 | db |
| DB_PORT | 数据库端口 | 5432 |
| DB_USER | 数据库用户 | postgres |
| DB_PASSWORD | 数据库密码 | postgres |
| DB_NAME | 数据库名 | community |
| JWT_SECRET | JWT密钥 | secret |
| JWT_EXPIRE | JWT过期时间 | 24h |

#### 前端环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| REACT_APP_API_URL | API地址 | http://localhost:8080 |

## 开发指南

### 添加新功能

1. 在 `backend/internal/model` 添加数据模型
2. 在 `backend/internal/repository` 添加数据访问层
3. 在 `backend/internal/service` 添加业务逻辑
4. 在 `backend/internal/handler` 添加API处理器
5. 在 `backend/internal/router` 添加路由
6. 在 `frontend/src/services` 添加API服务
7. 在 `frontend/src/pages` 添加页面组件
8. 在 `frontend/src/components` 添加通用组件

### 数据库迁移

数据库初始化脚本位于 `docker/init.sql`，包含所有表结构和初始数据。

## 部署说明

### 生产环境部署

1. 修改 `docker-compose.yml` 中的环境变量
2. 运行 `docker-compose up -d --build`
3. 配置Nginx反向代理
4. 配置SSL证书

### 国内镜像加速

项目已配置国内镜像源：
- Go: 七牛云镜像
- NPM: 淘宝镜像
- Docker: 阿里云镜像

## 许可证

MIT License
