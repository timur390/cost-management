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
		sum REAL,
		title TEXT,
		date TEXT,
		category_id INTEGER,
		FOREIGN KEY (category_id) REFERENCES categories(id)
	);`)
	if err != nil {
		fmt.Println(err)
		return
	}

	tpl := template.Must(template.ParseGlob("web/templates/*.html"))

	repo := repository.NewCostRepository(db)
	h := handlers.NewCostHandler(repo, tpl)

	http.HandleFunc("/", h.Home)
	http.HandleFunc("/cancel", h.Cancel)

	fmt.Println("Сервер четвертого этапа запущен на http://localhost:8080")
	_ = http.ListenAndServe(":8080", nil)
}
