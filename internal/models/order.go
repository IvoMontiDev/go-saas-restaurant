package models

import (
	"strings"
	"time"
)

// Canonical order states for the showcase FSM. Orders are inserted in
// "iniciado". The happy path is:
//
//	iniciado → (pendiente →)? en_cocina → listo → entregado → pago
//
// pendiente is an optional kitchen-queue intermediate. cancelado is a terminal
// escape hatch reachable from any non-terminal state.
const (
	OrderStateIniciado  = "iniciado"
	OrderStatePendiente = "pendiente"
	OrderStateEnCocina  = "en_cocina"
	OrderStateListo     = "listo"
	OrderStateEntregado = "entregado"
	OrderStatePago      = "pago"
	OrderStateCancelado = "cancelado"
)

// allowedOrderTransitions maps each estado to the set of estados reachable
// from it. Terminal states map to an empty set. Lookup keys are lowercased;
// callers must normalize (CanTransitionOrderState does so).
var allowedOrderTransitions = map[string]map[string]struct{}{
	OrderStateIniciado:  {OrderStatePendiente: {}, OrderStateEnCocina: {}, OrderStateCancelado: {}},
	OrderStatePendiente: {OrderStateEnCocina: {}, OrderStateCancelado: {}},
	OrderStateEnCocina:  {OrderStateListo: {}, OrderStateCancelado: {}},
	OrderStateListo:     {OrderStateEntregado: {}, OrderStateCancelado: {}},
	OrderStateEntregado: {OrderStatePago: {}, OrderStateCancelado: {}},
	OrderStatePago:      {}, // terminal
	OrderStateCancelado: {}, // terminal
}

// IsValidOrderState reports whether s is a canonical estado. Case- and
// whitespace-insensitive for robustness against legacy callers.
func IsValidOrderState(s string) bool {
	_, ok := allowedOrderTransitions[strings.ToLower(strings.TrimSpace(s))]
	return ok
}

// CanTransitionOrderState reports whether from→to is a legal transition per
// the canonical state machine. Returns false if either side is unknown or if
// the transition isn't in the allow-list. No-op transitions (from == to) are
// rejected — the service should short-circuit before calling this if it wants
// to treat that as idempotent.
func CanTransitionOrderState(from, to string) bool {
	fromNorm := strings.ToLower(strings.TrimSpace(from))
	toNorm := strings.ToLower(strings.TrimSpace(to))
	nexts, ok := allowedOrderTransitions[fromNorm]
	if !ok {
		return false
	}
	_, ok = nexts[toNorm]
	return ok
}

// Order represents a customer order (pedido)
type Order struct {
	ID          int       `json:"id_pedido" db:"id_pedido"`
	IDCliente   int       `json:"id_cliente" db:"id_cliente"`
	IDMesa      *int      `json:"id_mesa,omitempty" db:"id_mesa"`
	Total       float64   `json:"total" db:"total"`
	Estado      string    `json:"estado" db:"estado"`
	FechaCreado time.Time `json:"fecha_creado" db:"fecha_creado"`
}

// OrderItem represents a line item in an order
type OrderItem struct {
	ID             int     `json:"id_item" db:"id_item"`
	IDPedido       int     `json:"id_pedido" db:"id_pedido"`
	IDProducto     int     `json:"id_producto" db:"id_producto"`
	Cantidad       int     `json:"cantidad" db:"cantidad"`
	PrecioUnit     float64 `json:"precio_unitario" db:"precio_unitario"`
	Subtotal       float64 `json:"subtotal" db:"subtotal"`
	NombreProducto string  `json:"nombre_producto,omitempty" db:"nombre_producto"`
}

// CreateOrderRequest is intentionally small; it only supports the table-order
// flow needed to demonstrate transactional correctness.
type CreateOrderRequest struct {
	IDMesa     *int               `json:"id_mesa"`
	TipoPedido int                `json:"tipo_pedido"` // 1=table order
	Pin        string             `json:"pin" binding:"omitempty,min=4,max=6"`
	Items      []OrderItemRequest `json:"items" binding:"required,min=1"`
}

// OrderItemRequest represents an item to add to an order
type OrderItemRequest struct {
	IDProducto int `json:"id_producto" binding:"required"`
	Cantidad   int `json:"cantidad" binding:"required,min=1"`
}
