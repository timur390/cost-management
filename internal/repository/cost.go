package repository

import (
	"cost-management/internal/models"
	"database/sql"
)

type CostRepository struct {
	db *sql.DB
}

func NewCostRepository(db *sql.DB) *CostRepository {
	return &CostRepository{db: db}
}

func (r *CostRepository) GetAllCategories() ([]models.Category, error) {
	rows, err := r.db.Query("SELECT id, name FROM categories ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func (r *CostRepository) GetAll(categoryID string, dateFrom string, dateTo string) ([]models.Cost, error) {
	query := `
		SELECT c.id, c.sum, c.title, c.date, c.category_id, cat.name
		FROM costs c
		JOIN categories cat ON c.category_id = cat.id
		WHERE 1=1
	`
	var args []any

	if categoryID != "" {
		query += " AND c.category_id = ?"
		args = append(args, categoryID)
	}
	if dateFrom != "" {
		query += " AND c.date >= ?"
		args = append(args, dateFrom)
	}
	if dateTo != "" {
		query += " AND c.date <= ?"
		args = append(args, dateTo)
	}

	query += " ORDER BY c.id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Cost
	for rows.Next() {
		var c models.Cost
		err := rows.Scan(&c.ID, &c.Sum, &c.Title, &c.Date, &c.CategoryID, &c.CategoryName)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func (r *CostRepository) Create(sum float64, title string, date string, categoryID int) error {
	_, err := r.db.Exec(
		"INSERT INTO costs (sum, title, date, category_id) VALUES (?, ?, ?, ?)",
		sum, title, date, categoryID,
	)
	return err
}

func (r *CostRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM costs WHERE id = ?", id)
	return err
}
