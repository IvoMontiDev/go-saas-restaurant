// Package fiscal demonstrates the WSAA token rotation pattern used for
// ARCA (Argentina's tax authority) invoice emission.
//
// WSAA issues short-lived access tokens (~12h) per (tenant, service) pair.
// A naive implementation that shares one global mutex would serialize token
// renewal for ALL tenants/services on one lock. Instead, TokenCache keeps a
// per-key mutex in the locks map: renewing a token for tenantID=1/service=wsfe
// does not block tenantID=2/service=wsmtxca.
//
// This matters for invoice serialization: ARCA requires that no two requests
// for the same (tenant, punto_venta) run concurrently, because duplicate
// invoice numbers are a legal error. The per-key lock ensures that concurrent
// requests for different tenants proceed in parallel while requests for the
// same tenant/service queue on their dedicated lock.
//
// No actual WSAA HTTP calls are made here. This file demonstrates the cache
// structure and locking pattern only.
package fiscal

import (
	"sync"
	"time"
)

// tokenKey uniquely identifies a cached token.
type tokenKey struct {
	TenantID  int
	ServiceID string // e.g. "wsfe", "wsmtxca"
}

// cachedToken holds a WSAA access token and its expiry.
type cachedToken struct {
	Token     string
	ExpiresAt time.Time
}

// TokenCache caches WSAA access tokens per (tenantID, serviceID) pair.
// Each key has its own renewal mutex so independent (tenant, service) pairs
// renew concurrently without contention.
type TokenCache struct {
	mu     sync.RWMutex
	tokens map[tokenKey]*cachedToken
	locks  map[tokenKey]*sync.Mutex
}

// NewTokenCache returns an empty TokenCache.
func NewTokenCache() *TokenCache {
	return &TokenCache{
		tokens: make(map[tokenKey]*cachedToken),
		locks:  make(map[tokenKey]*sync.Mutex),
	}
}

// Get returns the cached token for (tenantID, serviceID) if it exists and has
// not expired. The boolean indicates whether the token is valid.
func (tc *TokenCache) Get(tenantID int, serviceID string) (string, bool) {
	k := tokenKey{TenantID: tenantID, ServiceID: serviceID}

	tc.mu.RLock()
	t, ok := tc.tokens[k]
	tc.mu.RUnlock()

	if !ok || t == nil || time.Now().After(t.ExpiresAt) {
		return "", false
	}
	return t.Token, true
}

// Set stores a token for (tenantID, serviceID) with the given expiry.
func (tc *TokenCache) Set(tenantID int, serviceID string, token string, expiresAt time.Time) {
	k := tokenKey{TenantID: tenantID, ServiceID: serviceID}

	tc.mu.Lock()
	tc.tokens[k] = &cachedToken{Token: token, ExpiresAt: expiresAt}
	tc.mu.Unlock()
}

// RenewLock returns the per-key mutex for (tenantID, serviceID), creating it
// if it does not exist. Callers Lock this mutex before performing a WSAA HTTP
// call and Unlock it after Set. This ensures that if two goroutines for the
// same (tenant, service) both find an expired token, only one makes the HTTP
// call; the second waits, then finds a valid token in Get.
func (tc *TokenCache) RenewLock(tenantID int, serviceID string) *sync.Mutex {
	k := tokenKey{TenantID: tenantID, ServiceID: serviceID}

	tc.mu.Lock()
	if _, ok := tc.locks[k]; !ok {
		tc.locks[k] = &sync.Mutex{}
	}
	m := tc.locks[k]
	tc.mu.Unlock()

	return m
}
