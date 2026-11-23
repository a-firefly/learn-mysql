package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"learnmysql/internal/httptool"
	"learnmysql/internal/model"

	"gorm.io/gorm"
)

type ProductInput struct {
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	Status     uint8  `json:"status"`
	CategoryID uint64 `json:"category_id"`
	PriceCents uint64 `json:"price_cents"`
	Stock      uint64 `json:"stock"`
}

func RegisteProductRoutes(mux *http.ServeMux, db *gorm.DB) {
	productDB := gorm.G[model.Product](db)

	// 1. 创建 POST /products
	mux.HandleFunc("POST /products", func(w http.ResponseWriter, r *http.Request) {
		in, err := httptool.ReadReqBody[ProductInput](w, r)
		if err != nil {
			return
		}

		in.SKU = strings.TrimSpace(in.SKU)
		in.Name = strings.TrimSpace(in.Name)

		if in.SKU == "" || in.Name == "" || in.CategoryID == 0 {
			http.Error(w, "parameter error", http.StatusBadRequest)
			return
		}

		product := model.Product{
			SKU:        in.SKU,
			Name:       in.Name,
			CategoryID: in.CategoryID,
			PriceCents: in.PriceCents,
			Stock:      in.Stock,
		}

		err = productDB.Create(r.Context(), &product)
		if err != nil {
			httptool.WriteError(w, err)
			return
		}

		httptool.WriteJSON(w, http.StatusOK, product)
	})

	// 2. 查询
	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := httptool.ParseID(w, r)
		if !ok {
			return
		}

		product, err := productDB.Where("id = ?", id).First(r.Context())
		if err != nil {
			httptool.WriteError(w, err)
			return
		}
		httptool.WriteJSON(w, http.StatusOK, product)
	})

	// 3. 更新
	mux.HandleFunc("PUT /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := httptool.ParseID(w, r)
		if !ok {
			return
		}

		in, err := httptool.ReadReqBody[ProductInput](w, r)
		if err != nil {
			return
		}

		product := model.Product{
			SKU:        in.SKU,
			Name:       in.Name,
			Status:     in.Status,
			CategoryID: in.CategoryID,
			PriceCents: in.PriceCents,
			Stock:      in.Stock,
		}

		/*
			**1. `err == nil` 时，`rows` 可能为 `0` 吗？**

			可以。`err == nil` 表示执行没有出错，不代表找到了记录。例如 `WHERE id = ?` 没有匹配任何用户时，会返回 `rows == 0`，通常不会返回 `gorm.ErrRecordNotFound`。

			另外，如果结构体中没有任何需要更新的字段，GORM 也可能不执行 UPDATE，返回 `0`。

			**2. 是不是只更新 `user` 中的非零值字段？**

			是的，传入结构体时，默认只更新非零值字段。对这里的 `Usr`：

			- `Name != ""`：更新 `name`。
			- `Email != ""`：更新 `email`。
			- `ID == 0`、`CreatedAt` 为零时间：跳过。

			这里的“零值”指 **Go 类型的零值**，与数据库里的旧值无关。若希望空字符串也能写入，可显式选择字段：[GORM 更新文档](https://gorm.io/docs/update.html)。

			```go
			rows, err := usersDB.
					Where("id = ?", id).
					Select("Name", "Email").
					Updates(r.Context(), user)
			```

			**3. 字段和数据库原值一样，`rows` 返回 `0` 还是 `1`？**

			你当前的 DSN 配置了 **`clientFoundRows=true`**，因此返回的是匹配行数。假设该 ID 存在且确实执行了 UPDATE，即使值完全相同，也返回 **`1`**。

			| 情况 | 当前配置 `true` | 默认配置 `false` |
			|---|---:|---:|
			| ID 不存在 | 0 | 0 |
			| ID 存在，值发生变化 | 1 | 1 |
			| ID 存在，值完全相同 | 1 | 0 |

			这是 MySQL 驱动的配置行为：[go-sql-driver/mysql 文档](https://pkg.go.dev/github.com/go-sql-driver/mysql#readme-clientfoundrows)。
		*/
		rows, err := productDB.Where("id = ?", id).Updates(r.Context(), product)
		if err != nil {
			httptool.WriteError(w, err)
			return
		}
		if rows == 0 {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("product not found"))
			return
		}
		w.Write([]byte("修改成功")) // 自动设置 status 200
	})

	// 4. 查询列表
	mux.HandleFunc("GET /products", func(w http.ResponseWriter, r *http.Request) {
		// list, err := productDB.Order("id DESC").Limit(10).Find(r.Context())
		list, err := productDB.
			Where("category_id = ? AND status = ?", 3, 2).
			Order("created_at DESC").
			Limit(20).
			Find(r.Context())
		if err != nil {
			httptool.WriteError(w, err)
			return
		}
		httptool.WriteJSON(w, http.StatusOK, list)
	})

	// 5. 删除
	mux.HandleFunc("DELETE /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := httptool.ParseID(w, r)
		if !ok {
			return
		}

		rows, err := productDB.Where("id = ?", id).Delete(r.Context())
		if err != nil {
			httptool.WriteError(w, err)
			return
		}
		if rows == 0 {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("product not found"))
			return
		}
		w.Write([]byte("删除成功")) // 自动设置 status 200
	})

	// 6. 批量创建数据
	mux.HandleFunc("POST /products/batch", func(w http.ResponseWriter, r *http.Request) {

		// 获取最大的 ID
		var maxID uint64
		err := productDB.Select("COALESCE(MAX(id), 0)").Scan(r.Context(), &maxID)

		maxID += 1

		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		num := 5000
		now := time.Now()
		products := make([]model.Product, 0, num)

		// 批量生成
		for i := range num {
			createdAt := now.Add(-time.Duration(6000 - i) * time.Minute)
			item := model.Product {
				SKU: fmt.Sprintf("sku-%06d", maxID + uint64(i)),
				Name: fmt.Sprintf("product-%06d", maxID + uint64(i)),
				CategoryID: uint64(i % 20 + 1),
				Status: uint8(i % 3 + 1),
				PriceCents: uint64(500 + i % 1000),
				Stock: uint64(i % 300 + 1),
				CreatedAt: createdAt,
				UpdatedAt: createdAt,
			}

			products = append(products, item)
		}

		err = productDB.CreateInBatches(r.Context(), &products, num)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		
		w.Write(fmt.Appendf(nil, "批量生成 %d 条产品成功", num)) // 自动设置 status 200
	})
}
