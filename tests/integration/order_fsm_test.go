package integration

import (
	"testing"

	"github.com/ivomonti/go-saas-restaurant/internal/models"
)

func TestOrderFSM(t *testing.T) {
	tests := []struct {
		from  string
		to    string
		valid bool
	}{
		{models.OrderStateIniciado, models.OrderStatePendiente, true},
		{models.OrderStateIniciado, models.OrderStateEnCocina, true},
		{models.OrderStatePendiente, models.OrderStateEnCocina, true},
		{models.OrderStateEnCocina, models.OrderStateListo, true},
		{models.OrderStateListo, models.OrderStateEntregado, true},
		{models.OrderStateEntregado, models.OrderStatePago, true},

		{models.OrderStateIniciado, models.OrderStateCancelado, true},
		{models.OrderStateEnCocina, models.OrderStateCancelado, true},

		{models.OrderStateEnCocina, models.OrderStatePendiente, false},
		{models.OrderStateIniciado, models.OrderStateListo, false},
		{models.OrderStatePago, models.OrderStateIniciado, false},
		{models.OrderStateCancelado, models.OrderStatePendiente, false},
		{"unknown", models.OrderStateEnCocina, false},
		{models.OrderStateIniciado, "unknown", false},
		{models.OrderStateIniciado, models.OrderStateIniciado, false},
	}

	for _, tt := range tests {
		t.Run(tt.from+"->"+tt.to, func(t *testing.T) {
			if got := models.CanTransitionOrderState(tt.from, tt.to); got != tt.valid {
				t.Fatalf("CanTransitionOrderState(%q, %q) = %v, want %v", tt.from, tt.to, got, tt.valid)
			}
		})
	}
}

func TestIsValidOrderState(t *testing.T) {
	valid := []string{
		models.OrderStateIniciado,
		models.OrderStatePendiente,
		models.OrderStateEnCocina,
		models.OrderStateListo,
		models.OrderStateEntregado,
		models.OrderStatePago,
		models.OrderStateCancelado,
		" EN_COCINA ",
	}
	for _, state := range valid {
		if !models.IsValidOrderState(state) {
			t.Fatalf("expected %q to be valid", state)
		}
	}

	invalid := []string{"", "ready", "pendente"}
	for _, state := range invalid {
		if models.IsValidOrderState(state) {
			t.Fatalf("expected %q to be invalid", state)
		}
	}
}
