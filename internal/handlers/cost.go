package handlers

import (
	"cost-management/internal/models"
	"cost-management/internal/repository"
	"html/template"
	"net/http"
	"strconv"
)

type CostHandler struct {
	Repo *repository.CostRepository
	Tpl  *template.Template
}

type HomePageData struct {
	Costs            []models.Cost
	Categories       []models.Category
	SelectedCategory string
	DateFrom         string
	DateTo           string
}

func NewCostHandler(repo *repository.CostRepository, tpl *template.Template) *CostHandler {
	return &CostHandler{Repo: repo, Tpl: tpl}
}

func (h *CostHandler) Home(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		categoryID := r.URL.Query().Get("category")
		dateFrom := r.URL.Query().Get("from")
		dateTo := r.URL.Query().Get("to")

		list, err := h.Repo.GetAll(categoryID, dateFrom, dateTo)
		if err != nil {
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			return
		}

		categories, err := h.Repo.GetAllCategories()
		if err != nil {
			http.Error(w, "Ошибка загрузки категорий", http.StatusInternalServerError)
			return
		}

		data := HomePageData{
			Costs:            list,
			Categories:       categories,
			SelectedCategory: categoryID,
			DateFrom:         dateFrom,
			DateTo:           dateTo,
		}

		_ = h.Tpl.ExecuteTemplate(w, "base.html", data)
		return
	}

	if r.Method == "POST" {
		sumStr := r.FormValue("sum")
		title := r.FormValue("title")
		date := r.FormValue("date")
		catIDStr := r.FormValue("category_id")

		sum, _ := strconv.ParseFloat(sumStr, 64)
		categoryID, _ := strconv.Atoi(catIDStr)

		_ = h.Repo.Create(sum, title, date, categoryID)

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
}

func (h *CostHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		idStr := r.FormValue("id")
		id, _ := strconv.Atoi(idStr)

		_ = h.Repo.Delete(id)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
