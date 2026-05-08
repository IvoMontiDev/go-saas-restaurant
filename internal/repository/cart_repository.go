package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
)

// CartRepository handles all transactional writes for the order flow.
// All methods accept a *sqlx.Tx: the transaction is owned by the service layer
// (OrderService.CreateTableOrder via WithTx) and passed down here.
type CartRepository struct {
	db *sqlx.DB
}

type LockedTableRow struct {
	Estado string        `db:"estado"`
	IDMozo sql.NullInt64 `db:"id_mozo"`
}

func NewCartRepository(db *sqlx.DB) *CartRepository {
	return &CartRepository{db: db}
}

func (r *CartRepository) GetTableForUpdate(ctx context.Context, tx *sqlx.Tx, tableID int) (*LockedTableRow, error) {
	var row LockedTableRow
	if err := tx.GetContext(ctx, &row, "SELECT estado, id_mozo FROM mesas WHERE id_mesa = ? FOR UPDATE", tableID); err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *CartRepository) InsertOrder(
	ctx context.Context,
	tx *sqlx.Tx,
	userID *int,
	tableID *int,
	waiterID *int,
	tipoPedido int,
	direccion *string,
	createdAt time.Time,
) (int, error) {
	var customer interface{}
	if userID != nil {
		customer = *userID
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO pedidos (id_cliente, id_mesa, id_mozo, estado, fecha_hora, tipo_pedido, direccion)
		VALUES (?, ?, ?, 'iniciado', ?, ?, ?)
	`, customer, tableID, waiterID, createdAt, tipoPedido, direccion)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (r *CartRepository) InsertOrderItem(ctx context.Context, tx *sqlx.Tx, orderID int, productID int, qty int) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO detallepedido (id_pedido, id_producto, cantidad, nuevo)
		VALUES (?, ?, ?, 1)
	`, orderID, productID, qty)
	return err
}

func (r *CartRepository) SetTableClaveIfUnset(ctx context.Context, tx *sqlx.Tx, tableID int, clave string) (int64, error) {
	res, err := tx.ExecContext(ctx,
		"UPDATE mesas SET clave = ? WHERE id_mesa = ? AND clave IS NULL",
		clave, tableID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *CartRepository) SetTableState(ctx context.Context, tx *sqlx.Tx, tableID int, state string) error {
	if state == "libre" || state == "paga" {
		_, err := tx.ExecContext(ctx, "UPDATE mesas SET estado = ?, clave = NULL WHERE id_mesa = ?", state, tableID)
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE mesas SET estado = ? WHERE id_mesa = ?", state, tableID)
	return err
}
