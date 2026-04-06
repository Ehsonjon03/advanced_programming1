package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"order-service/internal/repository"
	transport "order-service/internal/transport/http"
	"order-service/internal/usecase"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// 1. Подключение к СВОЕЙ базе данных (order_db)
	connStr := "user=zhuanz dbname=order_db sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к order_db:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("База order_db недоступна:", err)
	}
	fmt.Println("Успешно: Order Service подключен к order_db")

	// 2. Инициализация слоев (Manual Dependency Injection)
	// Репозиторий для работы с таблицей orders
	repo := repository.NewOrderRepo(db)

	// HTTP клиент с ТАЙМАУТОМ 2 СЕКУНДЫ (как в ТЗ)
	httpClient := &http.Client{
		Timeout: 2 * time.Second,
	}

	// UseCase (ему нужен repo и клиент для вызова платежки)
	uc := usecase.NewOrderUseCase(repo, httpClient)

	// Handler для обработки внешних запросов
	handler := transport.NewOrderHandler(uc)

	// 3. Настройка маршрутов через Gin
	r := gin.Default()

	// Эндпоинт для создания заказа
	r.POST("/orders", handler.CreateOrder)

	// 4. ЗАПУСК на порту 8080 (8081 занят платежкой)
	fmt.Println("Order Service запущен на порту :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Не удалось запустить сервер:", err)
	}
}
