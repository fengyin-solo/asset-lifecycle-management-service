# 资产管理系统 (assetmgmt)

纯 Go 标准库实现的资产管理后端服务，零第三方依赖。

## 运行

```bash
cd origin
go run ./cmd/server
```

服务默认监听 `:8080`，可通过环境变量 `PORT` 或 `ADDR` 修改。

## API 列表

### Asset 资产

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/assets | 创建资产 |
| GET | /api/assets | 资产列表（支持 `category`、`status`、`keyword` 过滤 + `page`/`size` 分页） |
| GET | /api/assets/stats | 按状态统计资产数量 |
| GET | /api/assets/{id} | 获取资产详情 |
| GET | /api/assets/{id}/history | 获取资产的领用/归还历史 |
| PUT | /api/assets/{id} | 更新资产 |
| DELETE | /api/assets/{id} | 删除资产 |

### Category 分类

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/categories | 创建分类 |
| GET | /api/categories | 分类列表（`page`/`size` 分页） |
| GET | /api/categories/{id} | 获取分类详情 |
| PUT | /api/categories/{id} | 更新分类 |
| DELETE | /api/categories/{id} | 删除分类 |

### Assignment 领用/归还记录

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/assignments | 创建领用/归还记录（业务亮点：状态机校验） |
| GET | /api/assignments | 记录列表（`page`/`size` 分页） |
| GET | /api/assignments/{id} | 获取记录详情 |
| DELETE | /api/assignments/{id} | 删除记录 |

### Supplier 供应商

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/suppliers | 创建供应商 |
| GET | /api/suppliers | 供应商列表（`name`、`status` 过滤 + 分页） |
| GET | /api/suppliers/{id} | 获取供应商详情 |
| PUT | /api/suppliers/{id} | 更新供应商 |
| DELETE | /api/suppliers/{id} | 删除供应商 |

### Maintenance 维修记录

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/maintenances | 创建维修记录（校验资产与供应商） |
| GET | /api/maintenances | 记录列表（`asset_id`、`status` 过滤 + 分页） |
| GET | /api/maintenances/{id} | 获取记录详情 |
| POST | /api/maintenances/{id}/transition | 维修状态流转（完成时资产恢复闲置） |
| DELETE | /api/maintenances/{id} | 删除记录 |

### 报表与批量操作

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/reports/categories | 按分类统计资产数量 |
| GET | /api/reports/top-assets | 按领用次数统计资产 TOP N |
| GET | /api/reports/maintenance | 维修状态分布与总费用统计 |
| POST | /api/assets/batch-retire | 批量报废所有闲置资产 |
| POST | /api/assets/batch-delete-idle | 批量删除所有闲置资产及其领用记录 |

## 响应格式

统一返回：
```json
{"code":0,"message":"ok","data":...}
```

## 实体

- **Asset**：资产（编号、名称、分类、状态 idle/in_use/retired、采购日期）
- **Category**：分类（名称、描述）
- **Assignment**：领用归还记录（资产、领用人、类型 assign/return、备注）
- **Supplier**：供应商（名称、联系人、电话、地址、状态 active/inactive）
- **MaintenanceRecord**：维修记录（资产、供应商、原因、费用、状态 pending/in_progress/completed/cancelled）
