//Запуск
1. cp .env.example .env
2. go mod tidy
3. go run main.go

//Запросы

//Книги

//Добавить книгу
Invoke-WebRequest -Method POST -Uri "http://localhost:8080/books" -ContentType "application/json" -Body '{"title":"Voina i mir","author":"Tolstoy","isbn":"123","year":1869}'

//Получить все книги
Invoke-WebRequest -Uri "http://localhost:8080/books" | Select -ExpandProperty Content

//Получить книги с фильтром по автору
Invoke-WebRequest -Uri "http://localhost:8080/books?author=Tolstoy" | Select -ExpandProperty Content

//Получить книги с фильтром по статусу
Invoke-WebRequest -Uri "http://localhost:8080/books?status=Available" | Select -ExpandProperty Content

//Получить книгу по ID
Invoke-WebRequest -Uri "http://localhost:8080/books/UUID-КНИГИ" | Select -ExpandProperty Content

//Обновить книгу
Invoke-WebRequest -Method PUT -Uri "http://localhost:8080/books/UUID-КНИГИ" -ContentType "application/json" -Body '{"title":"Voina i mir Tom 1","author":"Tolstoy","isbn":"123","year":1869}'

//Пользователи

//Зарегистрировать пользователя
Invoke-WebRequest -Method POST -Uri "http://localhost:8080/users" -ContentType "application/json" -Body '{"name":"Nikita Danilov","email":"nikdan@gmail.com"}'

//Получить книги на руках у пользователя
Invoke-WebRequest -Uri "http://localhost:8080/users/UUID-ПОЛЬЗОВАТЕЛЯ/books" | Select -ExpandProperty Content

//Выдача и возврат

//Выдать книгу
Invoke-WebRequest -Method POST -Uri "http://localhost:8080/issues" -ContentType "application/json" -Body '{"book_id":"UUID-КНИГИ","user_id":"UUID-ПОЛЬЗОВАТЕЛЯ"}'

//Вернуть книгу
Invoke-WebRequest -Method POST -Uri "http://localhost:8080/returns" -ContentType "application/json" -Body '{"book_id":"UUID-КНИГИ","user_id":"UUID-ПОЛЬЗОВАТЕЛЯ"}'
