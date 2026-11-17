package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"learnmysql/internal/httptool"
	"learnmysql/internal/model"

	"gorm.io/gorm"
)

// 存/取的输入参数
type SaveDrawInput struct {
	ID    int64 `json:"id"`
	Cents int64 `json:"cents"`
}

type TransferInput struct {
	FromID int64 `json:"from_id"`
	ToID   int64 `json:"to_id"`
	Cents  int64 `json:"cents"`
}

var (
	ErrSourceAccountOrFunds  = errors.New("余额不足或者源账户不存在")
	ErrTargetAccountNotFound = errors.New("目标账户不存在")
)

func RegisterAccountsRoutes(mux *http.ServeMux, db *gorm.DB) {
	// 转账
	// POST /transfer
	mux.HandleFunc("POST /transfer", func(w http.ResponseWriter, r *http.Request) {
		in, err := httptool.ReadReqBody[TransferInput](w, r)
		if err != nil {
			return
		}

		// 校验输入
		if in.Cents <= 0 || in.FromID <= 0 || in.ToID <= 0 || in.FromID == in.ToID {
			http.Error(w, "invalid transfer", http.StatusBadRequest)
			return
		}

		err = db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
			// 使用数据库表达式原子扣款，余额不足时不会更新。
			accontsDB := gorm.G[model.Account](tx)
			rows, err := accontsDB.
				Where("id = ? AND balance_cents >= ?", in.FromID, in.Cents).
				Update(r.Context(), "balance_cents", gorm.Expr("balance_cents - ?", in.Cents))
			if err != nil {
				return err
			}
			if rows != 1 {
				return ErrSourceAccountOrFunds
			}

			rows, err = accontsDB.
				Where("id = ?", in.ToID).
				Update(r.Context(), "balance_cents", gorm.Expr("balance_cents + ?", in.Cents))
			if err != nil {
				return err
			}
			if rows != 1 {
				return ErrTargetAccountNotFound
			}

			// 返回 nil 自动提交；返回错误则回滚，包括前面已完成的扣款。
			return nil
		})
		if err != nil {
			switch {
			case errors.Is(err, ErrSourceAccountOrFunds):
				http.Error(w, err.Error(), http.StatusConflict)
			case errors.Is(err, ErrTargetAccountNotFound):
				http.Error(w, err.Error(), http.StatusNotFound)
			default:
				httptool.WriteError(w, err)
			}

			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("转账成功"))
	})

	/* 账户表相关操作 */
	accountsDB := gorm.G[model.Account](db)
	// 获取账户列表
	mux.HandleFunc("GET /accounts", func(w http.ResponseWriter, r *http.Request) {
		list, err := accountsDB.
			Order("id DESC").
			Limit(10).
			Find(r.Context())
		if err != nil {
			httptool.WriteError(w, err)
			return
		}
		httptool.WriteJSON(w, http.StatusOK, list)
	})
	// 获取单个账户信息
	mux.HandleFunc("GET /accounts/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseAccID(w, r)
		if !ok {
			return
		}
		account, err := accountsDB.
			Where("id = ?", id).
			First(r.Context())
		if err != nil {
			httptool.WriteError(w, err)
			return
		}
		httptool.WriteJSON(w, http.StatusOK, account)
	})
	// 获取多个账户信息
	// 例如：GET /accounts/batch?ids=1,2,3,4,5
	mux.HandleFunc("GET /accounts/batch", func(w http.ResponseWriter, r *http.Request) {
		var ids []int64
		for _, value := range strings.Split(r.URL.Query().Get("ids"), ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			if err != nil || id <= 0 {
				http.Error(w, "ids must be a comma-separated list of positive integers", http.StatusBadRequest)
				return
			}
			ids = append(ids, id)
		}

		list, err := accountsDB.
			Where("id IN ?", ids).
			Order("id DESC").
			Find(r.Context())
		if err != nil {
			httptool.WriteError(w, err)
			return
		}
		httptool.WriteJSON(w, http.StatusOK, list)
	})
	// 给指定账户存钱
	mux.HandleFunc("PUT /accounts/save", func(w http.ResponseWriter, r *http.Request) {
		in, err := httptool.ReadReqBody[SaveDrawInput](w, r)
		if err != nil {
			return
		}

		// 校验输入
		if in.Cents <= 0 || in.ID <= 0 {
			http.Error(w, "invalid param", http.StatusBadRequest)
			return
		}

		rows, err := accountsDB.
			Where("id = ?", in.ID).
			Update(r.Context(), "balance_cents", gorm.Expr("balance_cents + ?", in.Cents))
		if err != nil {
			httptool.WriteError(w, err)
			return
		}

		if rows != 1 {
			http.Error(w, "账户不存在", http.StatusNotFound)
			return
		}

		w.Write([]byte("存款成功"))
	})
	// 给指定账户取钱
	mux.HandleFunc("PUT /accounts/draw", func(w http.ResponseWriter, r *http.Request) {
		in, err := httptool.ReadReqBody[SaveDrawInput](w, r)
		if err != nil {
			return
		}

		// 校验输入
		if in.Cents <= 0 || in.ID <= 0 {
			http.Error(w, "invalid param", http.StatusBadRequest)
			return
		}

		rows, err := accountsDB.
			Where("id = ? AND balance_cents >= ?", in.ID, in.Cents).
			Update(r.Context(), "balance_cents", gorm.Expr("balance_cents - ?", in.Cents))
		if err != nil {
			httptool.WriteError(w, err)
			return
		}

		if rows != 1 {
			http.Error(w, "账户不存在或者余额不足", http.StatusNotFound)
			return
		}

		w.Write([]byte("取款成功"))
	})
}

func parseAccID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid account id", http.StatusBadRequest)
		return 0, false
	}

	return id, true
}
