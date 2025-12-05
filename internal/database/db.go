package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq" // Драйвер PostgreSQL
)

var DB *sql.DB

// InitDB инициализирует подключение к базе данных
func InitDB() error {
	// Данные для подключения (используем твои)
	host := "localhost"
	port := "5432"
	user := "postgres"
	password := "123"
	dbname := "online-store"

	// Формируем строку подключения
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	// Открываем соединение
	var err error
	DB, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		return fmt.Errorf("ошибка подключения к БД: %v", err)
	}

	// Проверяем подключение
	err = DB.Ping()
	if err != nil {
		return fmt.Errorf("ошибка ping БД: %v", err)
	}

	log.Println("Успешно подключено к PostgreSQL!")
	return nil
}

// GetDB возвращает указатель на подключение к БД
func GetDB() *sql.DB {
	return DB
}
