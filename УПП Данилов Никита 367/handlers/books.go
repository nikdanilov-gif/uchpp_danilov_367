package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"upp_danilov_nikita_367/models"
	"upp_danilov_nikita_367/storage"

	"github.com/google/uuid"
)

func AddBook(w http.ResponseWriter, r *http.Request) {
	var b models.Book

	err := json.NewDecoder(r.Body).Decode(&b)
	if err != nil {
		log.Println("Ошибка декодирования JSON", err)
		w.WriteHeader(400)
		w.Write([]byte("Неверный формат JSON"))
		return
	}

	b.ID = uuid.New().String()
	b.Status = "Available"

	_, err = storage.DB.Exec(`
        insert into books (id, title, author, isbn, year, status)
        values (?, ?, ?, ?, ?, ?)`,
		b.ID, b.Title, b.Author, b.ISBN, b.Year, b.Status)

	if err != nil {
		log.Println("Ошибка вставки в базу", err)
		w.WriteHeader(500)
		w.Write([]byte("Ошибка сохранения в базу данных"))
		return
	}

	w.WriteHeader(201)
	json.NewEncoder(w).Encode(b)
}

func ListBooks(w http.ResponseWriter, r *http.Request) {
	author := r.URL.Query().Get("author")
	status := r.URL.Query().Get("status")
	pageStr := r.URL.Query().Get("page")

	page, _ := strconv.Atoi(pageStr)
	limit := 10
	offset := (page - 1) * limit
	if page < 1 {
		offset = 0
	}

	query := "select id, title, author, isbn, year, status from books where 1=1"
	args := []interface{}{}

	if author != "" {
		query += " and author = ?"
		args = append(args, author)
	}
	if status != "" {
		query += " and status = ?"
		args = append(args, status)
	}

	query += " limit ? offset ?"
	args = append(args, limit, offset)

	rows, err := storage.DB.Query(query, args...)
	if err != nil {
		log.Println("Ошибка выполнения запроса", err)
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

func GetBook(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/books/")
	if path == "" {
		w.WriteHeader(400)
		return
	}

	var b models.Book
	err := storage.DB.QueryRow(`
        select id, title, author, isbn, year, status
        from books where id = ?`, path).
		Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status)

	if err != nil {
		w.WriteHeader(404)
		w.Write([]byte("Книга не найдена"))
		return
	}

	json.NewEncoder(w).Encode(b)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/books/")
	if path == "" {
		w.WriteHeader(400)
		return
	}

	var exists string
	err := storage.DB.QueryRow("select id from books where id = ?", path).Scan(&exists)
	if err != nil {
		w.WriteHeader(404)
		w.Write([]byte("Книга не найдена"))
		return
	}

	var b models.Book
	err = json.NewDecoder(r.Body).Decode(&b)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("Неверный формат JSON"))
		return
	}

	_, err = storage.DB.Exec(`
        update books set title = ?, author = ?, isbn = ?, year = ?
        where id = ?`,
		b.Title, b.Author, b.ISBN, b.Year, path)

	if err != nil {
		log.Println("Ошибка обновления книги", err)
		w.WriteHeader(500)
		return
	}

	w.WriteHeader(200)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
