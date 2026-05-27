# 商品目录（product-service）

## 模型

```text
Category (树形 parent_id)
  └── Spu (标准产品：标题、描述、主图、上下架)
        └── Sku (可售单元：规格、价格、库存键)
```

- **订单 / 库存 / 评价** 使用的 `product_id` = **`sku_id`**
- 遗留 `POST /products` 会同时创建 `spu-{id}` + `sku_id`

## HTTP API（:18000）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/categories` | 创建类目 |
| GET | `/categories` | 类目列表（扁平，含 parent_id） |
| POST | `/brands` | 创建品牌 |
| GET | `/brands` | 品牌列表 |
| POST | `/spus` | 创建 SPU |
| GET | `/spus?categoryID=&brandID=&status=` | SPU 分页列表 |
| GET | `/spus/:spuID` | SPU 详情 |
| GET | `/spus/:spuID/skus` | SPU 下所有 SKU |
| POST | `/skus` | 创建 SKU |
| GET | `/skus/:skuID` | SKU 详情 |
| PATCH | `/skus/:skuID/status` | 上下架 `ON_SALE` / `OFF_SALE` |
| POST | `/products` | 快捷创建（SPU+SKU） |
| GET | `/products?categoryID=&page=` | 可售 SKU 列表（默认 ON_SALE） |
| GET | `/products/:productID` | 可售 SKU 详情 |

## 推荐上架流程

```bash
# 1. 类目与品牌
curl -X POST http://localhost:18000/categories -d '{"categoryID":"cat-digital","name":"数码"}'
curl -X POST http://localhost:18000/brands -d '{"brandID":"brd-acme","name":"Acme"}'

# 2. SPU
curl -X POST http://localhost:18000/spus -d '{
  "spuID":"spu-keyboard",
  "title":"机械键盘",
  "categoryID":"cat-digital",
  "brandID":"brd-acme",
  "description":"Gasket 结构"
}'

# 3. 多规格 SKU
curl -X POST http://localhost:18000/skus -d '{
  "skuID":"p1",
  "spuID":"spu-keyboard",
  "spec":"青轴",
  "price":19900
}'

# 4. 库存（inventory-service）
curl -X POST http://localhost:18000/inventory -d '{"productID":"p1","quantity":100}'
```

或继续用冒烟脚本的一行创建：`POST /products`（等价于快捷 SPU+SKU）。
