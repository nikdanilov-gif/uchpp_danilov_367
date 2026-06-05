package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
	"upp_danilov_nikita_367/storage"
)

type issueReq struct {
	BookID string `json:"book_id"`
	UserID string `json:"user_id"`
}

func IssueBook(w http.ResponseWriter, r *http.Request) {
	var req issueReq

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("Неверный запрос"))
		return
	}
	
	var userExists string
	err = storage.DB.QueryRow("select id from users where id = ?", req.UserID).Scan(&userExists)
	if err != nil {
		w.WriteHeader(404)
		w.Write([]byte("Пользователь не найден"))
		return
	}

	var status string
	err = storage.DB.QueryRow("select status from books where id = ?", req.BookID).Scan(&status)
	if err != nil {
		w.WriteHeader(404)
		w.Write([]byte("Книга не найдена"))
		return
	}

	if status != "Available" {
		w.WriteHeader(400)
		w.Write([]byte("Книга уже выдана"))
		return
	}

	issueDate := time.Now().Format("2006-01-02")
	dueDate := time.Now().AddDate(0, 0, 14).Format("2006-01-02")

	_, err = storage.DB.Exec(`
        insert into issues (book_id, user_id, issue_date, due_date, return_date)
        values (?, ?, ?, ?, null)`,
		req.BookID, req.UserID, issueDate, dueDate)

	if err != nil {
		log.Println("Ошибка выдачи книги:", err)
		w.WriteHeader(500)
		w.Write([]byte("Ошибка базы данных"))
		return
	}

	_, err = storage.DB.Exec("update books set status = 'Issued' where id = ?", req.BookID)
	if err != nil {
		log.Println("Ошибка обновления статуса:", err)
		w.WriteHeader(500)
		w.Write([]byte("Ошибка обновления статуса"))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Книга выдана"))
}

func ReturnBook(w http.ResponseWriter, r *http.Request) {
	var req issueReq

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("Неверный запрос"))
		return
	}

	var issueDate, dueDate string
	err = storage.DB.QueryRow(`
        select issue_date, due_date from issues 
        where book_id = ? and user_id = ? and return_date is null`,
		req.BookID, req.UserID).Scan(&issueDate, &dueDate)

	if err != nil {
		log.Println("Активная выдача не найдена:", err)
		w.WriteHeader(400)
		w.Write([]byte("Активная выдача не найдена"))
		return
	}

	returnDate := time.Now().Format("2006-01-02")

	_, err = storage.DB.Exec(`
        update issues set return_date = ?
        where book_id = ? and user_id = ? and return_date is null`,
		returnDate, req.BookID, req.UserID)

	if err != nil {
		log.Println("Ошибка возврата книги:", err)
		w.WriteHeader(500)
		w.Write([]byte("Ошибка возврата"))
		return
	}

	_, err = storage.DB.Exec("update books set status = 'Available' where id = ?", req.BookID)
	if err != nil {
		log.Println("Ошибка обновления статуса:", err)
		w.WriteHeader(500)
		w.Write([]byte("Ошибка обновления статуса"))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Книга возвращена"))
}
