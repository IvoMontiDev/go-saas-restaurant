package cache

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ivomonti/go-saas-restaurant/internal/models"
)

const menuCacheTTL = 12 * time.Hour

var globalVersion int64

type fullMenuPayload struct {
	Products      []models.Product     `json:"products"`
	Categories    []models.Category    `json:"categories"`
	Subcategories []models.SubCategory `json:"subcategories"`
}

type MenuCacheEntry struct {
	Products      []models.Product
	ProductsByID  map[int]*models.Product
	Categories    []models.Category
	Subcategories []models.SubCategory

	FullMenuJSON []byte
	FullMenuGzip []byte

	Version  int64
	ETag     string
	cachedAt time.Time
}

func (e *MenuCacheEntry) isExpired() bool {
	return time.Since(e.cachedAt) > menuCacheTTL
}

func buildSnapshot(e *MenuCacheEntry) {
	payload := fullMenuPayload{
		Products:      e.Products,
		Categories:    e.Categories,
		Subcategories: e.Subcategories,
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	e.FullMenuJSON = b

	var buf bytes.Buffer
	gz, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if _, err := gz.Write(b); err != nil {
		gz.Close()
		return
	}
	if err := gz.Close(); err != nil {
		return
	}
	e.FullMenuGzip = buf.Bytes()
}

type MenuCache struct {
	caches map[int]*MenuCacheEntry
	mu     sync.RWMutex
}

var (
	instance *MenuCache
	once     sync.Once
)

func GetInstance() *MenuCache {
	once.Do(func() {
		instance = &MenuCache{
			caches: make(map[int]*MenuCacheEntry),
		}
	})
	return instance
}

func (mc *MenuCache) GetMenuSnapshot(tenantID int) *MenuCacheEntry {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	entry, exists := mc.caches[tenantID]
	if !exists || entry == nil || entry.isExpired() {
		return nil
	}
	return entry
}

// SetCache replaces a tenant's full menu snapshot. Inputs are copied before the
// pointer is published, so later caller mutations cannot affect the cache.
func (mc *MenuCache) SetCache(tenantID int, entry *MenuCacheEntry) int64 {
	if entry == nil {
		entry = &MenuCacheEntry{}
	}

	v := atomic.AddInt64(&globalVersion, 1)

	prods := append([]models.Product(nil), entry.Products...)
	cats := append([]models.Category(nil), entry.Categories...)
	subs := append([]models.SubCategory(nil), entry.Subcategories...)

	immutable := &MenuCacheEntry{
		Products:      prods,
		ProductsByID:  buildProductIndex(prods),
		Categories:    cats,
		Subcategories: subs,
		Version:       v,
		ETag:          fmt.Sprintf(`"%d"`, v),
		cachedAt:      time.Now(),
	}
	buildSnapshot(immutable)

	mc.mu.Lock()
	mc.caches[tenantID] = immutable
	mc.mu.Unlock()

	return v
}

// MergeCache is a field-level replacement merge: a non-nil field in newEntry
// replaces that field, while nil means "keep the existing snapshot field".
// It does not append individual products.
func (mc *MenuCache) MergeCache(tenantID int, newEntry *MenuCacheEntry) int64 {
	if newEntry == nil {
		newEntry = &MenuCacheEntry{}
	}

	mc.mu.RLock()
	existing, ok := mc.caches[tenantID]
	if !ok || existing == nil || existing.isExpired() {
		existing = nil
	}
	mc.mu.RUnlock()

	v := atomic.AddInt64(&globalVersion, 1)

	merged := &MenuCacheEntry{
		Version:  v,
		ETag:     fmt.Sprintf(`"%d"`, v),
		cachedAt: time.Now(),
	}

	if newEntry.Products != nil {
		merged.Products = append([]models.Product(nil), newEntry.Products...)
		merged.ProductsByID = buildProductIndex(merged.Products)
	} else if existing != nil {
		merged.Products = append([]models.Product(nil), existing.Products...)
		merged.ProductsByID = buildProductIndex(merged.Products)
	}

	if newEntry.Categories != nil {
		merged.Categories = append([]models.Category(nil), newEntry.Categories...)
	} else if existing != nil {
		merged.Categories = append([]models.Category(nil), existing.Categories...)
	}

	if newEntry.Subcategories != nil {
		merged.Subcategories = append([]models.SubCategory(nil), newEntry.Subcategories...)
	} else if existing != nil {
		merged.Subcategories = append([]models.SubCategory(nil), existing.Subcategories...)
	}

	buildSnapshot(merged)

	mc.mu.Lock()
	mc.caches[tenantID] = merged
	mc.mu.Unlock()

	return v
}

func (mc *MenuCache) InvalidateMenu(tenantID int) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	delete(mc.caches, tenantID)
}

func (mc *MenuCache) IsCached(tenantID int) bool {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	entry, exists := mc.caches[tenantID]
	return exists && entry != nil && !entry.isExpired()
}

func buildProductIndex(products []models.Product) map[int]*models.Product {
	if products == nil {
		return nil
	}
	index := make(map[int]*models.Product, len(products))
	for i := range products {
		index[products[i].ID] = &products[i]
	}
	return index
}
