package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/ivomonti/go-saas-restaurant/internal/database"
	"github.com/ivomonti/go-saas-restaurant/internal/models"
	"github.com/ivomonti/go-saas-restaurant/internal/repository"
	"github.com/jmoiron/sqlx"
)

var ErrTableOccupied = errors.New("table is not available")

type OrderService struct {
	tm *database.TenantManager
}

func NewOrderService(tm *database.TenantManager) *OrderService {
	return &OrderService{tm: tm}
}

// CreateTableOrder is the deliberately small transactional example in this repo.
// It demonstrates the important boundary: begin a tenant transaction, lock the
// table row, validate under the lock, then write order + table state atomically.
func (s *OrderService) CreateTableOrder(
	ctx context.Context,
	tenantID int,
	tableID int,
	pin string,
	items []models.OrderItemRequest,
) (int, error) {
	db, err := s.tm.GetTenantConnection(tenantID)
	if err != nil {
		return 0, err
	}

	var orderID int

	err = s.tm.WithTx(ctx, tenantID, func(tx *sqlx.Tx) error {
		repo := repository.NewCartRepository(db) // db used for non-transactional reads in production; all showcase methods use tx

		row, err := repo.GetTableForUpdate(ctx, tx, tableID)
		if err != nil {
			return err
		}
		if strings.ToLower(strings.TrimSpace(row.Estado)) != "libre" {
			return ErrTableOccupied
		}

		idMesa := tableID
		var waiterID *int
		if row.IDMozo.Valid {
			id := int(row.IDMozo.Int64)
			waiterID = &id
		}

		id, err := repo.InsertOrder(ctx, tx, nil, &idMesa, waiterID, 1, nil, time.Now())
		if err != nil {
			return err
		}
		orderID = id

		for _, item := range items {
			if item.Cantidad <= 0 {
				return errors.New("item quantity must be positive")
			}
			if err := repo.InsertOrderItem(ctx, tx, orderID, item.IDProducto, item.Cantidad); err != nil {
				return err
			}
		}

		if _, err := repo.SetTableClaveIfUnset(ctx, tx, tableID, pin); err != nil {
			return err
		}
		return repo.SetTableState(ctx, tx, tableID, "ocupada")
	})

	return orderID, err
}
