package models

type User struct {
	ID           int
	Email        string
	PasswordHash string
}

type Category struct {
	ID   int
	Name string
}

type Cost struct {
	ID           int
	UserID       int
	Sum          float64
	Title        string
	Date         string
	CategoryID   int
	CategoryName string
}

type CategoryStat struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

type MonthStat struct {
	Month string  `json:"month"`
	Total float64 `json:"total"`
}
