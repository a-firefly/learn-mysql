package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"learnmysql/internal/handler"
	"learnmysql/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func main() {
	startServer()
}

func startServer() {
	log.Println("using gorm ...")

	dsn := "app:app_pass@tcp(127.0.0.1:3307)/appdb?parseTime=true&loc=UTC&timeout=5s&clientFoundRows=true" // 它让 MySQL 的 UPDATE 返回匹配行数，而不是实际发生变化的行数。否则对已有用户重复更新相同数据时，可能返回 0，导致程序错误地判断用户不存在。

	/*
		在完成初始化后，GORM 会自动 ping 数据库以检查数据库的可用性，若要禁用该特性，可将其设置为 true
		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
			DisableAutomaticPing: true,
		})
	*/
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// 学习阶段打印 SQL
	db = db.Debug()

	// 创建商品表和索引
	err = db.AutoMigrate(
		&model.User{},
		&model.Product{},
		&model.UserProfile{},
		&model.Order{},
		&model.OrderItem{},
		&model.Tag{},
	)
	if err != nil {
		log.Fatal(err)
	}

	err = runDemo(context.Background(), db)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// 注册用户相关路由
	handler.RegisteUserRoutes(mux, db)
	// 注册账户相关路由
	handler.RegisterAccountsRoutes(mux, db)
	// 注册商品相关路由
	handler.RegisteProductRoutes(mux, db)

	log.Println("HTTP server listening on 127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}

func runDemo(ctx context.Context, db *gorm.DB) error {
	suffix := fmt.Sprint(time.Now().UnixNano())
	fmt.Println("suffix:", suffix)

	// 1. 创建用户
	user := model.User{
		Name:  "Alice",
		Email: "alice-" + suffix + "qq.com",
	}

	if err := gorm.G[model.User](db).Create(ctx, &user); err != nil {
		return err
	}

	// 2. 创建用户资料
	profile := model.UserProfile{
		UserID:   user.ID,
		Nickname: "aligirl",
	}

	if err := gorm.G[model.UserProfile](db).Create(ctx, &profile); err != nil {
		return err
	}

	// 3. 创建商品
	product := model.Product{
		SKU:        "sku-ch05" + suffix,
		Name:       "Mate X 8",
		CategoryID: 1,
		Status:     1,
		PriceCents: 1000000,
		Stock:      100,
	}

	if err := gorm.G[model.Product](db).Create(ctx, &product); err != nil {
		return err
	}

	// 4. 创建标签
	tag := model.Tag{
		Name: "digital-" + suffix,
	}

	if err := gorm.G[model.Tag](db).Create(ctx, &tag); err != nil {
		return err
	}

	// 5. 商品与标签建立多对多关联
	// Append 将 tag 追加到 product.Tags，并在 product_tags 中间表写入商品 ID 和标签 ID 的关联记录。
	if err := db.Model(&product).Association("Tags").Append(&tag); err != nil {
		return err
	}

	// 6. 创建订单与订单明细
	var orderID uint64
	err := db.Transaction(func(tx *gorm.DB) error {
		order := model.Order{
			OrderNo:    "ORD-" + suffix,
			UserID:     user.ID,
			TotalCents: 19800,
			Status:     1,
		}

		err := gorm.G[model.Order](tx).Create(ctx, &order)
		if err != nil {
			return err
		}

		item := model.OrderItem{
			OrderID:        order.ID,
			ProductID:      product.ID,
			Quantity:       2,
			UnitPriceCents: 9900,
		}

		err = gorm.G[model.OrderItem](tx).Create(ctx, &item)
		if err != nil {
			return err
		}

		orderID = order.ID
		return nil
	})
	if err != nil {
		return err
	}

	// 7. 关联查询
	order, err := gorm.G[model.Order](db).
		Preload("User", nil).
		Preload("Items.Product", nil).
		Where("id = ?", orderID).
		First(ctx)
	if err != nil {
		return err
	}

	fmt.Printf(
		"订单：%s, 用户：%s, 明细数： %d\n",
		order.OrderNo,
		order.User.Name,
		len(order.Items),
	)

	// 8. 查询用户及资料
	loadedUser, err := gorm.G[model.User](db).
		Where("id = ?", order.User.ID).
		Preload("Profile", nil).
		Preload("Orders", nil).
		First(ctx)
	if err != nil {
		return err
	}

	fmt.Printf(
		"用户：%s, 详细资料: %s, 订单数: %d\n",
		loadedUser.Name,
		loadedUser.Profile.Nickname,
		len(loadedUser.Orders),
	)

	// 9. 查询商品以及标签
	loadedProduct, err := gorm.G[model.Product](db).
		Where("id = ?", product.ID).
		Preload("Tags", nil).
		First(ctx)

	if err != nil {
		return err
	}

	fmt.Printf(
		"商品：%s, 标签数: %d\n",
		loadedProduct.Name,
		len(loadedProduct.Tags),
	)

	// 10. 使用 JOIN 加载订单的所有用户
	joinedOrder, err := gorm.G[model.Order](db).
		Joins(clause.LeftJoin.Association("User"), nil).
		Where("orders.id = ?", orderID).
		First(ctx)

	if err != nil {
		return err
	}

	fmt.Printf("JOIN 加载用户: %s\n", joinedOrder.User.Name)


	return nil
}
