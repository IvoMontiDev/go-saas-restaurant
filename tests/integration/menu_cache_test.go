package integration

import (
	"fmt"
	"testing"

	"github.com/ivomonti/go-saas-restaurant/internal/cache"
	"github.com/ivomonti/go-saas-restaurant/internal/models"
)

// TestMenuCacheImmutability verifies that cache entries are immutable.
// Mutating the input slice does not affect cached state.
func TestMenuCacheImmutability(t *testing.T) {
	mc := cache.GetInstance()
	tenantID := 42

	products := []models.Product{
		{ID: 1, Nombre: "Burrito", Precio: 100.0, IDCategoria: 1},
	}

	mc.SetCache(tenantID, &cache.MenuCacheEntry{
		Products:      products,
		Categories:    []models.Category{},
		Subcategories: []models.SubCategory{},
	})

	// Mutate the original slice (this should NOT affect the cache).
	products[0].Nombre = "Modified"

	// Retrieve from cache and verify original value.
	entry := mc.GetMenuSnapshot(tenantID)
	if entry == nil {
		t.Fatal("cache entry is nil")
	}
	if entry.Products[0].Nombre != "Burrito" {
		t.Errorf("cache is mutable: got %q, want %q", entry.Products[0].Nombre, "Burrito")
	}
}

// TestMenuCacheETags verifies pre-formatted ETag generation.
func TestMenuCacheETags(t *testing.T) {
	mc := cache.GetInstance()
	tenantID := 43

	v1 := mc.SetCache(tenantID, &cache.MenuCacheEntry{
		Products:      []models.Product{},
		Categories:    []models.Category{},
		Subcategories: []models.SubCategory{},
	})

	entry1 := mc.GetMenuSnapshot(tenantID)
	if entry1 == nil {
		t.Fatal("entry1 is nil")
	}

	if entry1.ETag != fmt.Sprintf(`"%d"`, v1) {
		t.Errorf("ETag = %q, want %q", entry1.ETag, fmt.Sprintf(`"%d"`, v1))
	}

	// Update cache, get new version.
	v2 := mc.SetCache(tenantID, &cache.MenuCacheEntry{
		Products:      []models.Product{{ID: 1, Nombre: "New", Precio: 50.0, IDCategoria: 1}},
		Categories:    []models.Category{},
		Subcategories: []models.SubCategory{},
	})

	if v2 == v1 {
		t.Errorf("version should increment: v1=%d, v2=%d", v1, v2)
	}

	entry2 := mc.GetMenuSnapshot(tenantID)
	if entry2.ETag == entry1.ETag {
		t.Error("ETag should change on update")
	}
}

// BenchmarkMenuCacheHotPath measures allocation count on the hot path.
// Goal: 0 allocs/op (pre-built snapshots served directly).
func BenchmarkMenuCacheHotPath(b *testing.B) {
	mc := cache.GetInstance()
	tenantID := 100

	// Populate cache.
	mc.SetCache(tenantID, &cache.MenuCacheEntry{
		Products: []models.Product{
			{ID: 1, Nombre: "Burrito", Precio: 100.0, IDCategoria: 1},
			{ID: 2, Nombre: "Taco", Precio: 50.0, IDCategoria: 1},
		},
		Categories:    []models.Category{{ID: 1, Nombre: "Mexican"}},
		Subcategories: []models.SubCategory{},
	})

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		mc.GetMenuSnapshot(tenantID)
	}
}
