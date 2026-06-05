package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
	"upp_danilov_nikita_367/models"
	"upp_danilov_nikita_367/storage"

	"github.com/google/uuid"
)

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	var u models.User

	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("Неверный формат JSON"))
		return
	}

	u.ID = uuid.New().String()
	u.RegistrationDate = time.Now().Format("2006-01-02")

	_, err = storage.DB.Exec(`
        insert into users (id, name, email, registration_date)
        values (?, ?, ?, ?)`,
		u.ID, u.Name, u.Email, u.RegistrationDate)

	if err != nil {
		log.Println("Ошибка регистрации пользователя", err)
		w.WriteHeader(500)
		w.Write([]byte("Ошибка сохранения"))
		return
	}

	w.WriteHeader(201)
	json.NewEncoder(w).Encode(u)
}

func GetUserBooks(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/users/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		w.WriteHeader(400)
		return
	}
	userID := parts[0]

	var exists string
	err := storage.DB.QueryRow("select id from users where id = ?", userID).Scan(&exists)
	if err != nil {
		w.WriteHeader(404)
		w.Write([]byte("Пользователь не найден"))
		return
	}

	rows, err := storage.DB.Query(`
        select b.id, b.title, b.author, b.isbn, b.year, b.status
        from issues i
        join books b on i.book_id = b.id
        where i.user_id = ? and i.return_date is null`, userID)

	if err != nil {
		log.Println("Ошибка запроса книг пользователя", err)
		w.WriteHeader(500)
		return
	}
	defer rows.Close()

	books := []models.Book{}
	for rows.Next() {
		var b models.Book
		rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status)
		books = append(books, b)
	}

	json.NewEncoder(w).Encode(books)
}
