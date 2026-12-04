package models

type Category struct {
	ID   int
	Name string
}

type Cost struct {
	ID           int
	Sum          float64
	Title        string
	Date         string
	CategoryID   int
	CategoryName string
}
