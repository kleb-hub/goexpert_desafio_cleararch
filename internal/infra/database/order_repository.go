package database

import (
	"database/sql"

	"github.com/devfullcycle/20-CleanArch/internal/entity"
)

type OrderRepository struct {
	Db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{Db: db}
}

func (r *OrderRepository) Save(order *entity.Order) error {
	stmt, err := r.Db.Prepare("INSERT INTO orders (id, price, tax, final_price) VALUES (?, ?, ?, ?)")
	if err != nil {
		return err
	}
	_, err = stmt.Exec(order.ID, order.Price, order.Tax, order.FinalPrice)
	if err != nil {
		return err
	}
	return nil
}

func (r *OrderRepository) FindAll() ([]entity.Order, error) {
	stmt, err := r.Db.Prepare("Select id, price, tax, final_price from orders")
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	orders, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer orders.Close()

	var result []entity.Order
	for orders.Next() {
		var order entity.Order
		err = orders.Scan(&order.ID, &order.Price, &order.Tax, &order.FinalPrice)
		if err != nil {
			return nil, err
		}
		result = append(result, order)
	}
	if err := orders.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

