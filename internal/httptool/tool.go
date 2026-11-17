package httptool

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) ||
		errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		http.Error(w, "email already exists", http.StatusConflict)
		return
	}

	log.Printf("database error: %v", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func ParseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return 0, false
	}

	return id, true
}

func ReadReqBody[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var in T

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&in); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return in, err
	}

	return in, nil
}
