package handlers

import (
	"context"
	"cost-management/internal/models"
	"cost-management/internal/repository"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type contextKey string

const userIDKey contextKey = "userID"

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
	FormError        string
	InputSum         string
	InputTitle       string
	InputDate        string
	InputCategoryID  int
}

func NewCostHandler(repo *repository.CostRepository, tpl *template.Template) *CostHandler {
	return &CostHandler{Repo: repo, Tpl: tpl}
}

func generateSessionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (h *CostHandler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, err := h.Repo.GetUserIDBySession(cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}

func (h *CostHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		_ = h.Tpl.ExecuteTemplate(w, "register.html", nil)
		return
	}

	if r.Method == "POST" {
		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")

		if email == "" || !strings.Contains(email, "@") {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "register.html", "Введите корректный email")
			return
		}

		if len(password) < 6 {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "register.html", "Пароль должен быть не короче 6 символов")
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
			return
		}

		err = h.Repo.CreateUser(email, string(hash))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "register.html", "Пользователь с таким email уже существует")
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func (h *CostHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		_ = h.Tpl.ExecuteTemplate(w, "login.html", nil)
		return
	}

	if r.Method == "POST" {
		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")

		if email == "" || password == "" {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "login.html", "Заполните email и пароль")
			return
		}

		user, err := h.Repo.GetUserByEmail(email)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "login.html", "Неверный email или пароль")
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = h.Tpl.ExecuteTemplate(w, "login.html", "Неверный email или пароль")
			return
		}

		sessionID := generateSessionID()
		expiresAt := time.Now().Add(24 * time.Hour)
		if err := h.Repo.CreateSession(sessionID, user.ID, expiresAt); err != nil {
			http.Error(w, "Ошибка создания сессии", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Expires:  expiresAt,
			Path:     "/",
			HttpOnly: true,
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (h *CostHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		_ = h.Repo.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		MaxAge: -1,
		Path:   "/",
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *CostHandler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		_ = h.Tpl.ExecuteTemplate(w, "404.html", nil)
		return
	}

	userID := r.Context().Value(userIDKey).(int)

	if r.Method == "GET" {
		categoryID := r.URL.Query().Get("category")
		dateFrom := r.URL.Query().Get("from")
		dateTo := r.URL.Query().Get("to")

		list, err := h.Repo.GetAll(userID, categoryID, dateFrom, dateTo)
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
		sumStr := strings.TrimSpace(r.FormValue("sum"))
		title := strings.TrimSpace(r.FormValue("title"))
		date := strings.TrimSpace(r.FormValue("date"))
		catIDStr := r.FormValue("category_id")

		sum, errSum := strconv.ParseFloat(sumStr, 64)
		categoryID, errCat := strconv.Atoi(catIDStr)

		var validationErr string
		if errSum != nil || sum <= 0 {
			validationErr = "Сумма операции должна быть положительным числом"
		} else if title == "" {
			validationErr = "Название покупки не может быть пустым"
		} else if _, err := time.Parse("2006-01-02", date); err != nil {
			validationErr = "Укажите корректную дату"
		} else if errCat != nil {
			validationErr = "Выберите корректную категорию"
		} else {
			exists, err := h.Repo.CategoryExists(categoryID)
			if err != nil {
				http.Error(w, "Ошибка проверки категории", http.StatusInternalServerError)
				return
			}
			if !exists {
				validationErr = "Выбранная категория не существует"
			}
		}

		if validationErr != "" {
			list, _ := h.Repo.GetAll(userID, "", "", "")
			categories, _ := h.Repo.GetAllCategories()

			w.WriteHeader(http.StatusBadRequest)
			data := HomePageData{
				Costs:           list,
				Categories:      categories,
				FormError:       validationErr,
				InputSum:        sumStr,
				InputTitle:      title,
				InputDate:       date,
				InputCategoryID: categoryID,
			}
			_ = h.Tpl.ExecuteTemplate(w, "base.html", data)
			return
		}

		if err := h.Repo.Create(userID, sum, title, date, categoryID); err != nil {
			http.Error(w, "Ошибка при сохранении записи", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
}

func (h *CostHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	userID := r.Context().Value(userIDKey).(int)
	idStr := r.FormValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID записи", http.StatusBadRequest)
		return
	}

	err = h.Repo.Delete(id, userID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Запись не найдена", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка удаления записи", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *CostHandler) StatsPage(w http.ResponseWriter, r *http.Request) {
	_ = h.Tpl.ExecuteTemplate(w, "stats.html", nil)
}

func (h *CostHandler) StatsByCategoryAPI(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int)
	dateFrom := r.URL.Query().Get("from")
	dateTo := r.URL.Query().Get("to")

	stats, err := h.Repo.GetStatsByCategory(userID, dateFrom, dateTo)
	if err != nil {
		http.Error(w, "Ошибка расчёта статистики", http.StatusInternalServerError)
		return
	}

	if stats == nil {
		stats = []models.CategoryStat{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(stats)
}

func (h *CostHandler) StatsByMonthAPI(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int)
	year := r.URL.Query().Get("year")

	stats, err := h.Repo.GetStatsByMonth(userID, year)
	if err != nil {
		http.Error(w, "Ошибка расчёта статистики", http.StatusInternalServerError)
		return
	}

	if stats == nil {
		stats = []models.MonthStat{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(stats)
}
