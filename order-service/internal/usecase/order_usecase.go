package usecase

import (
	"bytes"
	"encoding/json"
	"net/http"
	"order-service/internal/domain"
	"order-service/internal/repository"
	"time"
)

type OrderUseCase struct {
	repo       *repository.OrderRepo
	httpClient *http.Client
}

// Название должно быть именно NewOrderUseCase (с большой буквы!)
func NewOrderUseCase(r *repository.OrderRepo, client *http.Client) *OrderUseCase {
	return &OrderUseCase{
		repo:       r,
		httpClient: client,
	}
}

func (u *OrderUseCase) CreateOrder(ord domain.Order) (string, error) {
	ord.Status = "Pending"
	ord.CreatedAt = time.Now()

	// Сохраняем в базу заказов
	if err := u.repo.Save(ord); err != nil {
		return "", err
	}

	// Вызываем платежный сервис
	paymentReq, _ := json.Marshal(map[string]interface{}{
		"order_id": ord.ID,
		"amount":   ord.Amount,
	})

	resp, err := u.httpClient.Post("http://localhost:8081/payments", "application/json", bytes.NewBuffer(paymentReq))
	if err != nil {
		// Здесь сработает таймаут 2 секунды, если платежка зависнет
		return "Failed: Payment Service timeout or error", nil
	}
	defer resp.Body.Close()

	return "Order created and processed", nil
}
