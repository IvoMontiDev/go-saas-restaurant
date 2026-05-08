package handler

import (
	"context"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ivomonti/go-saas-restaurant/internal/cache"
	"github.com/ivomonti/go-saas-restaurant/internal/events"
	"github.com/ivomonti/go-saas-restaurant/pkg/response"
)

type MenuHandler struct {
	cache *cache.MenuCache
	hub   *events.Hub
}

func NewMenuHandler() *MenuHandler {
	return &MenuHandler{
		cache: cache.GetInstance(),
		hub:   events.GetHub(),
	}
}

// GetFullMenu returns the pre-gzipped menu snapshot with ETag header.
// Hot path: reads prebuilt bytes from the cache and treats them as read-only.
func (h *MenuHandler) GetFullMenu(c *gin.Context) {
	tenantID := c.GetInt("tenant_id")

	entry := h.cache.GetMenuSnapshot(tenantID)
	if entry == nil {
		response.Error(c, 404, "MENU_NOT_CACHED", "menú no cacheado")
		return
	}

	c.Header("ETag", entry.ETag)
	c.Header("X-Menu-Version", strconv.FormatInt(entry.Version, 10))
	c.Header("Content-Encoding", "gzip")
	c.Header("Content-Type", "application/json")
	c.Data(200, "application/json", entry.FullMenuGzip)
}

// rebuildAndBroadcast rebuilds the menu cache snapshot and signals SSE clients.
// Called as a goroutine after any write that modifies the menu:
//
//	go h.rebuildAndBroadcast(context.Background(), tenantID)
//
// Decoupling the rebuild from the write handler keeps write latency independent
// of snapshot construction time (JSON encode + gzip). The goroutine uses
// context.Background() so the rebuild completes even after the HTTP response
// has been sent.
//
// Sequencing guarantee: MergeCache atomically swaps the snapshot and increments
// the monotonic version before BroadcastMenuUpdate fires. Clients never receive
// a version number that does not yet exist in the cache.
//
// In production, products/categories/subcategories are fetched in parallel via
// errgroup.WithContext before the MergeCache call. Fetch calls are omitted here;
// the ordering and decoupling are the pattern being demonstrated.
func (h *MenuHandler) rebuildAndBroadcast(ctx context.Context, tenantID int) {
	// Production: parallel fetch via errgroup.
	//   g, gctx := errgroup.WithContext(ctx)
	//   g.Go(func() error { products, err = repo.GetAll(gctx); return err })
	//   g.Go(func() error { categories, err = repo.GetAllCategories(gctx); return err })
	//   g.Go(func() error { subcategories, err = repo.GetAllSubcategories(gctx); return err })
	//   if err := g.Wait(); err != nil { log.Printf(...); return }

	version := h.cache.MergeCache(tenantID, &cache.MenuCacheEntry{
		// Populated from parallel fetch in production.
	})

	h.hub.BroadcastMenuUpdate(tenantID, version)
	log.Printf("[menu] rebuild complete: tenant %d version %d", tenantID, version)
}
