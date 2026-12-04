package repository

import (
	"cost-management/internal/models"
	"database/sql"
	"time"
)

type CostRepository struct {
	db *sql.DB
}

func NewCostRepository(db *sql.DB) *CostRepository {
	return &CostRepository{db: db}
}

func (r *CostRepository) CreateUser(email string, passwordHash string) error {
	_, err := r.db.Exec("INSERT INTO users (email, password_hash) VALUES (?, ?)", email, passwordHash)
	return err
}

func (r *CostRepository) GetUserByEmail(email string) (models.User, error) {
	var u models.User
	err := r.db.QueryRow("SELECT id, email, password_hash FROM users WHERE email = ?", email).
		Scan(&u.ID, &u.Email, &u.PasswordHash)
	return u, err
}

func (r *CostRepository) CreateSession(sessionID string, userID int, expiresAt time.Time) error {
	_, err := r.db.Exec(
		"INSERT INTO sessions (session_id, user_id, expires_at) VALUES (?, ?, ?)",
		sessionID, userID, expiresAt.Format(time.RFC3339),
	)
	return err
}

func (r *CostRepository) GetUserIDBySession(sessionID string) (int, error) {
	var userID int
	var expiresStr string

	err := r.db.QueryRow("SELECT user_id, expires_at FROM sessions WHERE session_id = ?", sessionID).
		Scan(&userID, &expiresStr)
	if err != nil {
		return 0, err
	}

	expiresAt, err := time.Parse(time.RFC3339, expiresStr)
	if err != nil || time.Now().After(expiresAt) {
		_ = r.DeleteSession(sessionID)
		return 0, sql.ErrNoRows
	}

	return userID, nil
}

func (r *CostRepository) DeleteSession(sessionID string) error {
	_, err := r.db.Exec("DELETE FROM sessions WHERE session_id = ?", sessionID)
	return err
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

func (r *CostRepository) CategoryExists(categoryID int) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM categories WHERE id = ?", categoryID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CostRepository) GetAll(userID int, categoryID string, dateFrom string, dateTo string) ([]models.Cost, error) {
	query := `
		SELECT c.id, c.user_id, c.sum, c.title, c.date, c.category_id, cat.name
		FROM costs c
		JOIN categories cat ON c.category_id = cat.id
		WHERE c.user_id = ?
	`
	args := []any{userID}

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
		err := rows.Scan(&c.ID, &c.UserID, &c.Sum, &c.Title, &c.Date, &c.CategoryID, &c.CategoryName)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func (r *CostRepository) Create(userID int, sum float64, title string, date string, categoryID int) error {
	_, err := r.db.Exec(
		"INSERT INTO costs (user_id, sum, title, date, category_id) VALUES (?, ?, ?, ?, ?)",
		userID, sum, title, date, categoryID,
	)
	return err
}

func (r *CostRepository) Delete(id int, userID int) error {
	res, err := r.db.Exec("DELETE FROM costs WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *CostRepository) GetStatsByCategory(userID int, dateFrom string, dateTo string) ([]models.CategoryStat, error) {
	query := `
		SELECT cat.name, SUM(c.sum)
		FROM costs c
		JOIN categories cat ON c.category_id = cat.id
		WHERE c.user_id = ?
	`
	args := []any{userID}

	if dateFrom != "" {
		query += " AND c.date >= ?"
		args = append(args, dateFrom)
	}
	if dateTo != "" {
		query += " AND c.date <= ?"
		args = append(args, dateTo)
	}

	query += " GROUP BY cat.name ORDER BY SUM(c.sum) DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.CategoryStat
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.Category, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}

func (r *CostRepository) GetStatsByMonth(userID int, year string) ([]models.MonthStat, error) {
	query := `
		SELECT substr(c.date, 1, 7) AS month, SUM(c.sum)
		FROM costs c
		WHERE c.user_id = ?
	`
	args := []any{userID}

	if year != "" {
		query += " AND substr(c.date, 1, 4) = ?"
		args = append(args, year)
	}

	query += " GROUP BY month ORDER BY month ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.MonthStat
	for rows.Next() {
		var s models.MonthStat
		if err := rows.Scan(&s.Month, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}
