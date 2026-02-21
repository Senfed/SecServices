package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepo struct {
	DB *pgxpool.Pool
}

func NewOrderRepo(db *pgxpool.Pool) *OrderRepo {
	return &OrderRepo{DB: db}
}

// Список заказов "красивым join" (для экрана Orders)
func (r *OrderRepo) List(ctx context.Context) ([]OrderView, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT
		  o.order_id,
		  c.name  AS client_name,
		  p.name  AS provider_name,
		  s.name  AS service_name,
		  ps.price,
		  o.status,
		  o.start_date,
		  o.end_date,
		  o.title,
		  o.description
		FROM orders o
		JOIN clients c ON c.client_id = o.client_id
		JOIN provider_services ps ON ps.provider_service_id = o.provider_service_id
		JOIN providers p ON p.provider_id = ps.provider_id
		JOIN services s  ON s.service_id  = ps.service_id
		ORDER BY o.order_id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []OrderView
	for rows.Next() {
		var o OrderView
		var endDate *time.Time

		if err := rows.Scan(
			&o.OrderID,
			&o.ClientName,
			&o.Provider,
			&o.Service,
			&o.Price,
			&o.Status,
			&o.StartDate,
			&endDate,
			&o.Title,
			&o.Description,
		); err != nil {
			return nil, err
		}
		o.EndDate = endDate
		out = append(out, o)
	}

	return out, rows.Err()
}

// Создание заказа
func (r *OrderRepo) Create(ctx context.Context, clientID, providerServiceID int, title, description string) error {
	_, err := r.DB.Exec(ctx, `
		INSERT INTO orders(client_id, provider_service_id, start_date, title, description, status)
		VALUES ($1, $2, CURRENT_DATE, $3, $4, 'Новый')
	`, clientID, providerServiceID, title, description)

	return err
}

// Обновление заказа (описание + статус + дата окончания)
func (r *OrderRepo) Update(ctx context.Context, orderID int, description, status string, endDate *time.Time) error {
	_, err := r.DB.Exec(ctx, `
		UPDATE orders
		SET description = $2,
		    status = $3,
		    end_date = $4
		WHERE order_id = $1
	`, orderID, description, status, endDate)

	return err
}
