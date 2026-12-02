package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "modernc.org/sqlite"
)

func TestGetUsers(t *testing.T) {
	db, _ = sql.Open("sqlite", ":memory:")
	defer db.Close()
	db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, age INTEGER)`)

	req, _ := http.NewRequest("GET", "/users", nil)
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleUsers).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Неверный статус: %v", status)
	}
}
