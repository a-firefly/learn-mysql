package main

import (
	"log"
	"net/http"

	"learnmysql/internal/handler"
	"learnmysql/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

/*
GORM 默认将结构体名转为蛇形命名的复数形式作为表名，因此：
- Usr → usrs
- User → users

type Usr struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func (u Usr) TableName() string {
	return "users"
}
*/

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
	if err := db.AutoMigrate(&model.Product{}); err != nil {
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
