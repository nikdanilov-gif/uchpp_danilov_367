package storage

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB(path string) error {
	var err error
	DB, err = sql.Open("sqlite", path)
	if err != nil {
		return err
	}

	sqlStmt := `
    create table if not exists books (
        id text primary key,
        title text,
        author text,
        isbn text,
        year integer,
        status text
    );
    create table if not exists users (
        id text primary key,
        name text,
        email text,
        registration_date text
    );
    create table if not exists issues (
        book_id text,
        user_id text,
        issue_date text,
        due_date text,
        return_date text
    );
    `
	_, err = DB.Exec(sqlStmt)
	if err != nil {
		return err
	}

	log.Println("База данных готова к работе")
	return nil
}
