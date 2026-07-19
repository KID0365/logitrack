# LogiTrack API 文档

## 通用约定

默认地址：`http://localhost:8080`。除健康检查外，业务接口前缀为 `/api/v1`，请求和响应使用 JSON。

成功响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

错误响应不包含 `data`：

```json
{
  "code": 1002,
  "message": "order not found"
}
```

实际使用的业务码：

| 业务码 | 含义 |
| --- | --- |
| `0` | 请求成功 |
| `1001` | 参数错误 |
| `1002` | 订单不存在 |
| `1004` | 非法状态流转或并发状态冲突 |
| `1005` | 仓库不存在 |
| `5000` | 服务器内部错误 |

当前代码没有返回 `1003`。所有响应均由 Request ID 中间件设置 `X-Request-ID` 响应头。

## 1. 健康检查

- 功能：检查 HTTP 服务是否可访问。
- 方法与路径：`GET /health`
- Path 参数：无
- Query 参数：无
- 请求体：无
- 成功状态码：`200 OK`

成功响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "status": "healthy"
  }
}
```

- 可能的错误状态码：正常情况下无业务错误；未恢复的内部异常由 Recovery 返回 `500` / `5000`。
- 注意事项：该接口只表示服务进程可响应，不主动检查每次请求时的数据库状态。

## 2. 创建仓库

- 功能：创建仓库。
- 方法与路径：`POST /api/v1/warehouses`
- Path 参数：无
- Query 参数：无
- JSON 请求体：

```json
{
  "name": "Shanghai Hub",
  "address": "Acceptance Test Address 1",
  "city": "Shanghai"
}
```

三个字段均必填；最大长度依次为 128、255、64，纯空格会被业务层拒绝。

- 成功状态码：`201 Created`
- 成功响应示例：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "name": "Shanghai Hub",
    "address": "Acceptance Test Address 1",
    "city": "Shanghai",
    "created_at": "2026-07-19T14:30:00+08:00",
    "updated_at": "2026-07-19T14:30:00+08:00"
  }
}
```

- 错误：`400` / `1001`（请求体或字段无效），`500` / `5000`（数据库等内部错误）。
- 注意事项：当前没有仓库重名业务码或删除、修改接口。

## 3. 查询仓库列表

- 功能：查询全部仓库，按 `id DESC` 排序。
- 方法与路径：`GET /api/v1/warehouses`
- Path、Query 参数和请求体：无
- 成功状态码：`200 OK`
- 成功响应示例：

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": 1,
      "name": "Shanghai Hub",
      "address": "Acceptance Test Address 1",
      "city": "Shanghai",
      "created_at": "2026-07-19T14:30:00+08:00",
      "updated_at": "2026-07-19T14:30:00+08:00"
    }
  ]
}
```

- 错误：`500` / `5000`。
- 注意事项：空结果返回 `[]`，当前接口不分页。

## 4. 查询仓库详情

- 功能：按 ID 查询仓库。
- 方法与路径：`GET /api/v1/warehouses/:id`
- Path 参数：`id`，正整数仓库 ID。
- Query 参数和请求体：无
- 成功状态码：`200 OK`
- 成功响应：`data` 与“创建仓库”返回的仓库对象结构一致。
- 错误：`400` / `1001`（ID 非法），`404` / `1005`（仓库不存在），`500` / `5000`。
- 注意事项：`0`、负数和非数字 ID 均返回参数错误。

## 5. 查询仓库下订单

- 功能：分页查询指定仓库的订单。
- 方法与路径：`GET /api/v1/warehouses/:id/orders`
- Path 参数：`id`，正整数仓库 ID。
- Query 参数：

| 参数 | 必填 | 默认值 | 规则 |
| --- | --- | --- | --- |
| `page` | 否 | `1` | 正整数 |
| `page_size` | 否 | `10` | `1` 到 `100` |
| `status` | 否 | 无 | 支持的订单状态；会 TrimSpace 并转大写 |

- 请求体：无
- 成功状态码：`200 OK`
- 成功响应：与“分页查询订单”的列表结构一致。
- 错误：`400` / `1001`（ID、分页或状态筛选无效），`404` / `1005`（仓库不存在），`500` / `5000`。
- 注意事项：`warehouse_id` 固定来自路径，查询参数不能覆盖；显式 `page=0` 或 `page_size=0` 返回 `400`。

## 6. 创建订单

- 功能：创建物流订单并在同一事务中写入首条 `CREATED` 轨迹。
- 方法与路径：`POST /api/v1/orders`
- Path、Query 参数：无
- JSON 请求体：

```json
{
  "warehouse_id": 1,
  "sender_name": "Acceptance Sender",
  "receiver_name": "Acceptance Receiver",
  "receiver_phone": "000-0000-0000",
  "receiver_address": "Acceptance Test Address 2"
}
```

`warehouse_id` 必须为正整数；其余字段必填，纯空格会被拒绝。字符串最大长度依次为 64、64、32、255。

- 成功状态码：`201 Created`
- 成功响应示例：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 10,
    "tracking_no": "LT20260719A1B2C3D4E5F6",
    "status": "CREATED"
  }
}
```

- 错误：`400` / `1001`（请求体或字段无效），`404` / `1005`（仓库不存在），`500` / `5000`。
- 注意事项：状态和物流单号由服务端生成；当前没有单独映射物流单号重复业务码。

## 7. 分页查询订单

- 功能：按条件分页查询订单，按 `created_at DESC, id DESC` 稳定排序。
- 方法与路径：`GET /api/v1/orders`
- Path 参数和请求体：无
- Query 参数：

| 参数 | 必填 | 默认值 | 规则 |
| --- | --- | --- | --- |
| `page` | 否 | `1` | 正整数 |
| `page_size` | 否 | `10` | `1` 到 `100` |
| `status` | 否 | 无 | 支持的订单状态；会 TrimSpace 并转大写 |
| `warehouse_id` | 否 | 无 | 正整数仓库 ID |

- 成功状态码：`200 OK`
- 成功响应示例：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 10,
        "tracking_no": "LT20260719A1B2C3D4E5F6",
        "warehouse_id": 1,
        "status": "CREATED",
        "receiver_name": "Acceptance Receiver",
        "created_at": "2026-07-19T14:31:00+08:00"
      }
    ],
    "page": 1,
    "page_size": 10,
    "total": 1
  }
}
```

- 错误：`400` / `1001`（分页、状态或仓库筛选无效），`500` / `5000`。
- 注意事项：空页的 `items` 返回 `[]`；显式 `page=0`、`page_size=0`、`page_size=101` 均返回 `400`。该接口筛选仓库 ID 时不额外验证仓库是否存在。

## 8. 按 ID 查询订单

- 功能：查询完整订单详情。
- 方法与路径：`GET /api/v1/orders/:id`
- Path 参数：`id`，正整数订单 ID。
- Query 参数和请求体：无
- 成功状态码：`200 OK`
- 成功响应示例：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 10,
    "tracking_no": "LT20260719A1B2C3D4E5F6",
    "warehouse_id": 1,
    "status": "CREATED",
    "sender_name": "Acceptance Sender",
    "receiver_name": "Acceptance Receiver",
    "receiver_phone": "000-0000-0000",
    "receiver_address": "Acceptance Test Address 2",
    "created_at": "2026-07-19T14:31:00+08:00",
    "updated_at": "2026-07-19T14:31:00+08:00"
  }
}
```

- 错误：`400` / `1001`（ID 非法），`404` / `1002`（订单不存在），`500` / `5000`。
- 注意事项：`0`、负数和非数字 ID 均返回参数错误。

## 9. 按物流单号查询订单

- 功能：按物流单号查询完整订单详情。
- 方法与路径：`GET /api/v1/orders/tracking/:tracking_no`
- Path 参数：`tracking_no`，非空且不超过 32 字符。
- Query 参数和请求体：无
- 成功状态码：`200 OK`
- 成功响应：`data` 与“按 ID 查询订单”结构一致。
- 错误：`400` / `1001`（物流单号无效），`404` / `1002`（订单不存在），`500` / `5000`。
- 注意事项：静态路由 `/tracking/:tracking_no` 在 `/:id` 之前注册，不会被当成订单 ID 路由。

## 10. 更新订单状态

- 功能：校验状态机，并在同一事务中更新订单和新增轨迹。
- 方法与路径：`PUT /api/v1/orders/:id/status`
- Path 参数：`id`，正整数订单 ID。
- Query 参数：无
- JSON 请求体：

```json
{
  "status": "PICKED_UP",
  "location": "Shanghai Hub",
  "description": "Package collected"
}
```

`status` 和 `location` 必填，最大长度为 32 和 128；`description` 可选，最大长度 255。服务层会 TrimSpace，状态会转为大写。

允许的完整流转：

```text
CREATED → PICKED_UP
CREATED → CANCELLED
PICKED_UP → IN_TRANSIT
PICKED_UP → CANCELLED
IN_TRANSIT → AT_STATION
AT_STATION → OUT_FOR_DELIVERY
OUT_FOR_DELIVERY → DELIVERED
```

`DELIVERED` 和 `CANCELLED` 是终止状态，同状态重复更新也不允许。

- 成功状态码：`200 OK`
- 成功响应示例：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 10,
    "tracking_no": "LT20260719A1B2C3D4E5F6",
    "previous_status": "CREATED",
    "status": "PICKED_UP"
  }
}
```

- 错误：`400` / `1001`（ID、请求体或目标状态无效），`404` / `1002`（订单不存在），`409` / `1004`（非法流转或并发状态冲突），`500` / `5000`。
- 注意事项：更新条件包含订单 ID 和旧状态；冲突后不会写入轨迹。

## 11. 查询完整物流轨迹

- 功能：查询订单的全部物流轨迹。
- 方法与路径：`GET /api/v1/orders/:id/tracking-events`
- Path 参数：`id`，正整数订单 ID。
- Query 参数和请求体：无
- 成功状态码：`200 OK`
- 成功响应示例：

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "status": "CREATED",
      "location": "Shanghai Hub",
      "description": "物流订单已创建",
      "created_at": "2026-07-19T14:31:00+08:00"
    },
    {
      "status": "PICKED_UP",
      "location": "Shanghai Hub",
      "description": "Package collected",
      "created_at": "2026-07-19T14:32:00+08:00"
    }
  ]
}
```

- 错误：`400` / `1001`（ID 非法），`404` / `1002`（订单不存在），`500` / `5000`。
- 注意事项：服务先区分订单不存在，再查询轨迹；轨迹按 `created_at ASC, id ASC` 稳定排序，存在订单但无轨迹时返回 `[]`。
