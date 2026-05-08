// Package identity defines the three-tier actor model used for request dispatch.
//
// Every request resolves to exactly one Actor before reaching business logic.
// Resolution order (from the production middleware chain):
//  1. JWT present and valid -> KindUser (authenticated staff/admin).
//  2. No JWT, but a per-table session token present -> KindGuestTable (dine-in
//     guest whose identity spans the table session until bill is settled).
//  3. Neither present, or an off-premises context (takeaway/delivery) ->
//     KindGuestOrder (anonymous; identity is scoped to a single order token).
//
// The three tiers exist because a restaurant has three meaningfully different
// trust levels: employees who can perform admin actions, dine-in guests who
// share a table session and can split the bill, and off-premises customers
// whose only trusted identifier is the order they placed.
//
// In production, Kind is encoded as a plain string ("user" / "guest") with the
// guest sub-tiers inferred from which pointer fields are set. This package uses
// explicit constants for readability; the fields and semantics are identical.
package identity

// ActorKind identifies which authentication tier resolved this actor.
// Production value: "user" or "guest" (flat string); sub-tiers inferred by fields.
type ActorKind = string

const (
	KindUser       ActorKind = "user"
	KindGuestTable ActorKind = "guest_table" // dine-in: spans the table session
	KindGuestOrder ActorKind = "guest_order" // off-premises: per-order anonymous
)

// Role constants for KindUser actors. Extracted directly from Gobeto.
const (
	RoleUser       = "user"
	RoleStaff      = "staff"
	RoleAdmin      = "admin"
	RoleSuperAdmin = "super_admin"
)

// Actor is the resolved identity for a single request.
// Constructed by middleware; never constructed from request body fields.
// JSON tags match the production wire format.
type Actor struct {
	Type     ActorKind `json:"type"`
	TenantID int       `json:"tenant_id"`

	// Role is non-empty only for KindUser. Values: RoleUser, RoleStaff, RoleAdmin, RoleSuperAdmin.
	Role string `json:"role,omitempty"`

	// UserID is non-nil only for KindUser.
	UserID *int `json:"user_id,omitempty"`

	// TableID is non-nil for KindGuestTable.
	TableID *int `json:"table_id,omitempty"`

	// SessionID is the per-guest UUID v4 from the JWT `sid` claim.
	// Set for KindGuestTable. Identifies a physical guest across requests and
	// is used to associate participants for bill-splitting.
	SessionID *string `json:"session_id,omitempty"`

	// OrderID is non-nil for KindGuestOrder.
	OrderID *int `json:"order_id,omitempty"`
}
