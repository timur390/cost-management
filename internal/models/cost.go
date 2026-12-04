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
