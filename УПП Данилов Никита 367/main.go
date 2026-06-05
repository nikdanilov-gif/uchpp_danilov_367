package main

import (
	"log"
	"net/http"
	"os"
	"upp_danilov_nikita_367/handlers"
	"upp_danilov_nikita_367/storage"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./db/library.db"
	}

	err := storage.InitDB(dbPath)
	if err != nil {
		log.Fatal("Ошибка подключения к базе:", err)
	}

	http.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			handlers.AddBook(w, r)
		case "GET":
			handlers.ListBooks(w, r)
		default:
			w.WriteHeader(405)
		}
	})

	http.HandleFunc("/books/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetBook(w, r)
		case "PUT":
			handlers.UpdateBook(w, r)
		default:
			w.WriteHeader(405)
		}
	})

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			handlers.RegisterUser(w, r)
		} else {
			w.WriteHeader(405)
		}
	})

	http.HandleFunc("/users/", handlers.GetUserBooks)

	http.HandleFunc("/issues", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			handlers.IssueBook(w, r)
		} else {
			w.WriteHeader(405)
		}
	})

	http.HandleFunc("/returns", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			handlers.ReturnBook(w, r)
		} else {
			w.WriteHeader(405)
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Сервер запущен на порту", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
