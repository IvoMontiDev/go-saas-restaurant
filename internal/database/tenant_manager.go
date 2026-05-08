package database

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"github.com/ivomonti/go-saas-restaurant/internal/cache"
	"github.com/ivomonti/go-saas-restaurant/internal/config"
	"github.com/ivomonti/go-saas-restaurant/internal/models"
)

const (
	adminMaxOpenConns = 10
	adminMaxIdleConns = 3
	adminConnLifetime = 5 * time.Minute

	tenantMaxOpenConns = 25
	tenantMaxIdleConns = 10
	tenantConnLifetime = 5 * time.Minute

	tenantIdleTTL    = 90 * time.Minute
	evictionInterval = 1 * time.Minute
)

type TenantManager struct {
	adminDB *sqlx.DB

	tenantCache     map[int]*models.Tenant
	settingsCache   map[int]*models.TenantSettings
	connectionCache map[int]*sqlx.DB
	lastAccess      map[int]time.Time

	mu sync.RWMutex

	cacheTTL      time.Duration
	lastCacheLoad time.Time

	stopCh chan struct{}

	cfg *config.Config
}

var (
	tenantManagerInstance *TenantManager
	tenantManagerOnce     sync.Once
)

func GetTenantManager() *TenantManager {
	tenantManagerOnce.Do(func() {
		tenantManagerInstance = &TenantManager{
			tenantCache:     make(map[int]*models.Tenant),
			settingsCache:   make(map[int]*models.TenantSettings),
			connectionCache: make(map[int]*sqlx.DB),
			lastAccess:      make(map[int]time.Time),
			cacheTTL:        5 * time.Minute,
			stopCh:          make(chan struct{}),
		}
	})
	return tenantManagerInstance
}

func (tm *TenantManager) Initialize(cfg *config.Config) error {
	tm.cfg = cfg

	adminDSN := buildAdminDSN(cfg)

	db, err := sqlx.Open("mysql", adminDSN)
	if err != nil {
		return fmt.Errorf("admin DB open failed: %w", err)
	}
	db.SetMaxOpenConns(adminMaxOpenConns)
	db.SetMaxIdleConns(adminMaxIdleConns)
	db.SetConnMaxLifetime(adminConnLifetime)

	if err := db.Ping(); err != nil {
		return fmt.Errorf("admin DB ping failed: %w", err)
	}

	tm.adminDB = db

	go tm.runEvictor()
	return nil
}

func buildAdminDSN(cfg *config.Config) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?parseTime=true",
		cfg.Database.AdminUser, cfg.Database.AdminPassword,
		cfg.Database.AdminHost, cfg.Database.AdminPort, cfg.Database.AdminDBName,
	)
}

func (tm *TenantManager) GetTenant(tenantID int) (*models.Tenant, error) {
	tm.mu.RLock()
	lastLoad := tm.lastCacheLoad
	tenant, ok := tm.tenantCache[tenantID]
	tm.mu.RUnlock()

	if time.Since(lastLoad) > tm.cacheTTL {
		// Production: triggers a background reload of the full tenants table
		// so GetTenant returns fresh data on the next call without blocking
		// the current request on a DB round-trip.
		// Omitted in showcase: reload body queries adminDB and repopulates tenantCache.
	}
	if ok {
		return tenant, nil
	}

	if tm.adminDB == nil {
		return nil, fmt.Errorf("admin database is not initialized")
	}

	var loaded models.Tenant
	err := tm.adminDB.Get(&loaded, `
		SELECT id, name, db_name, active
		FROM tenants
		WHERE id = ? AND active = TRUE
	`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant %d not found: %w", tenantID, err)
	}

	tm.mu.Lock()
	tm.tenantCache[tenantID] = &loaded
	tm.mu.Unlock()

	return &loaded, nil
}

// GetTenantSettings returns per-tenant feature flags from the settings cache.
// Production: cache miss triggers a SELECT from the tenant DB; flags control
// MercadoPago, ARCA, delivery, takeaway, and bill-splitting features per tenant.
// Showcase: returns an empty TenantSettings (no DB query) to keep the focus on
// the cache and connection-pool patterns rather than the settings schema.
func (tm *TenantManager) GetTenantSettings(tenantID int) (*models.TenantSettings, error) {
	tm.mu.RLock()
	settings, ok := tm.settingsCache[tenantID]
	tm.mu.RUnlock()
	if ok {
		return settings, nil
	}
	settings = &models.TenantSettings{TenantID: tenantID}
	tm.mu.Lock()
	tm.settingsCache[tenantID] = settings
	tm.mu.Unlock()
	return settings, nil
}

func (tm *TenantManager) GetTenantConnection(tenantID int) (*sqlx.DB, error) {
	tm.mu.RLock()
	db, exists := tm.connectionCache[tenantID]
	var last time.Time
	if exists {
		last = tm.lastAccess[tenantID]
	}
	tm.mu.RUnlock()

	if exists {
		if time.Since(last) > time.Minute {
			tm.mu.Lock()
			tm.lastAccess[tenantID] = time.Now()
			tm.mu.Unlock()
		}
		return db, nil
	}

	tenant, err := tm.GetTenant(tenantID)
	if err != nil {
		return nil, err
	}

	tm.mu.Lock()
	defer tm.mu.Unlock()
	if db, exists := tm.connectionCache[tenantID]; exists {
		return db, nil
	}

	dsn := buildTenantDSN(tm.cfg, tenant.DBName)

	db, err = sqlx.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("tenant DB open failed: %w", err)
	}
	db.SetMaxOpenConns(tenantMaxOpenConns)
	db.SetMaxIdleConns(tenantMaxIdleConns)
	db.SetConnMaxLifetime(tenantConnLifetime)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	tm.connectionCache[tenantID] = db
	tm.lastAccess[tenantID] = time.Now()
	log.Printf("✓ Tenant %d connected → %s", tenantID, tenant.DBName)
	return db, nil
}

func buildTenantDSN(cfg *config.Config, dbName string) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?parseTime=true",
		cfg.Database.TenantUser, cfg.Database.TenantPassword,
		cfg.Database.TenantHost, cfg.Database.TenantPort, dbName,
	)
}

func (tm *TenantManager) InvalidateCache(tenantID int) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	delete(tm.tenantCache, tenantID)
	delete(tm.settingsCache, tenantID)
}

func (tm *TenantManager) GetAdminDB() *sqlx.DB {
	return tm.adminDB
}

func (tm *TenantManager) GetAllTenantIDs() []int {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	ids := make([]int, 0, len(tm.tenantCache))
	for id := range tm.tenantCache {
		ids = append(ids, id)
	}
	return ids
}

func (tm *TenantManager) WithTx(ctx context.Context, tenantID int, fn func(tx *sqlx.Tx) error) error {
	db, err := tm.GetTenantConnection(tenantID)
	if err != nil {
		return err
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (tm *TenantManager) CloseAll() {
	select {
	case <-tm.stopCh:
	default:
		close(tm.stopCh)
	}

	tm.mu.Lock()
	adminDB := tm.adminDB
	connections := make(map[int]*sqlx.DB, len(tm.connectionCache))
	for id, db := range tm.connectionCache {
		connections[id] = db
	}
	tm.connectionCache = make(map[int]*sqlx.DB)
	tm.lastAccess = make(map[int]time.Time)
	tm.mu.Unlock()

	for tenantID := range connections {
		cache.GetInstance().InvalidateMenu(tenantID)
	}
	for tenantID, db := range connections {
		if err := db.Close(); err != nil {
			log.Printf("❌ error closing tenant %d DB: %v", tenantID, err)
		}
	}
	if adminDB != nil {
		adminDB.Close()
	}
	log.Println("✓ All DB connections closed")
}

func (tm *TenantManager) runEvictor() {
	ticker := time.NewTicker(evictionInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			tm.evictIdleTenants(time.Now())
		case <-tm.stopCh:
			return
		}
	}
}

func (tm *TenantManager) evictIdleTenants(now time.Time) {
	type evictItem struct {
		tenantID int
		db       *sqlx.DB
	}

	var victims []evictItem

	tm.mu.Lock()
	for tenantID, last := range tm.lastAccess {
		if now.Sub(last) <= tenantIdleTTL {
			continue
		}
		victims = append(victims, evictItem{
			tenantID: tenantID,
			db:       tm.connectionCache[tenantID],
		})
		delete(tm.connectionCache, tenantID)
		delete(tm.lastAccess, tenantID)
	}
	tm.mu.Unlock()

	for _, v := range victims {
		cache.GetInstance().InvalidateMenu(v.tenantID)
		if v.db != nil {
			if err := v.db.Close(); err != nil {
				log.Printf("eviction close failed for tenant %d: %v", v.tenantID, err)
			}
		}
	}
}
