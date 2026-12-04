package main

import (
	"cost-management/internal/handlers"
	"cost-management/internal/repository"
	"database/sql"
	"fmt"
	"html/template"
	"net/http"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "finance.db")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS sessions (
		session_id TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL,
		expires_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	);

	INSERT OR IGNORE INTO categories (name) VALUES 
		('Еда'),
		('Транспорт'),
		('Жильё'),
		('Развлечения'),
		('Прочее');

	CREATE TABLE IF NOT EXISTS costs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		sum REAL,
		title TEXT,
		date TEXT,
		category_id INTEGER,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (category_id) REFERENCES categories(id)
	);`)
	if err != nil {
		fmt.Println(err)
		return
	}

	tpl := template.Must(template.ParseGlob("web/templates/*.html"))

	repo := repository.NewCostRepository(db)
	h := handlers.NewCostHandler(repo, tpl)

	http.HandleFunc("/register", h.Register)
	http.HandleFunc("/login", h.Login)
	http.HandleFunc("/logout", h.Logout)
	http.HandleFunc("/", h.AuthMiddleware(h.Home))
	http.HandleFunc("/cancel", h.AuthMiddleware(h.Cancel))
	http.HandleFunc("/stats", h.AuthMiddleware(h.StatsPage))
	http.HandleFunc("/api/stats/by-category", h.AuthMiddleware(h.StatsByCategoryAPI))
	http.HandleFunc("/api/stats/by-month", h.AuthMiddleware(h.StatsByMonthAPI))

	fmt.Println("Сервер шестого этапа запущен на http://localhost:8080")
	_ = http.ListenAndServe(":8080", nil)
}
