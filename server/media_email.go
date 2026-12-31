package main

import (
	"io"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/adminauth"
	"github.com/webdavao/site/server/internal/media"
)

var (
	safeRecordIDRe = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	emailMediaExt  = map[string]string{
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
	}
)

const (
	maxCachedEmailPNGEntries = 64
	maxCachedEmailPNGBytes   = 64 * 1024 * 1024
)

type pngCache struct {
	mu    sync.RWMutex
	items map[string][]byte
	bytes int
}

func newPNGCache() *pngCache {
	return &pngCache{items: make(map[string][]byte)}
}

func (c *pngCache) get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	b, ok := c.items[key]
	return b, ok
}

func (c *pngCache) set(key string, val []byte) {
	if len(val) == 0 || len(val) > maxCachedEmailPNGBytes/4 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if existing, ok := c.items[key]; ok {
		c.bytes -= len(existing)
		delete(c.items, key)
	}
	if len(c.items) >= maxCachedEmailPNGEntries || c.bytes+len(val) > maxCachedEmailPNGBytes {
		clear(c.items)
		c.bytes = 0
	}
	c.items[key] = val
	c.bytes += len(val)
}

func isAllowedEmailMediaCollection(col string) bool {
	return col == "events" || col == "newsletter_issues"
}

func isSafeMediaFilename(name string) bool {
	if name == "" || strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") || strings.ContainsRune(name, 0) {
		return false
	}
	if path.Base(name) != name {
		return false
	}
	return media.IsWebP(name) || media.IsEmailSafeExt(name)
}

func registerEmailMedia(app core.App) {
	cache := newPNGCache()

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/api/media/email/{collection}/{recordId}/{filename}", func(e *core.RequestEvent) error {
			collection := strings.TrimSpace(e.Request.PathValue("collection"))
			recordID := strings.TrimSpace(e.Request.PathValue("recordId"))
			filename := strings.TrimSpace(e.Request.PathValue("filename"))

			if !isAllowedEmailMediaCollection(collection) || !safeRecordIDRe.MatchString(recordID) || !isSafeMediaFilename(filename) {
				return e.NotFoundError("media not found", nil)
			}

			record, err := e.App.FindRecordById(collection, recordID)
			if err != nil || record == nil {
				return e.NotFoundError("media not found", err)
			}

			isSuperuser := adminauth.IsSuperuserRequest(e)
			switch collection {
			case "events":
				if (!record.GetBool("published") && !isSuperuser) || record.GetString("cover_image") != filename {
					return e.NotFoundError("media not found", nil)
				}
			case "newsletter_issues":
				if (record.GetString("status") != "published" && !isSuperuser) || !slices.Contains(record.GetStringSlice("media"), filename) {
					return e.NotFoundError("media not found", nil)
				}
			}

			cacheControl := "public, max-age=86400"
			isPrivateDraft := isSuperuser && ((collection == "events" && !record.GetBool("published")) || (collection == "newsletter_issues" && record.GetString("status") != "published"))
			if isPrivateDraft {
				cacheControl = "private, no-store"
				e.Response.Header().Set("Vary", "Cookie, Authorization")
			}

			cacheKey := collection + "/" + recordID + "/" + filename
			if media.IsWebP(filename) {
				if cached, ok := cache.get(cacheKey); ok {
					e.Response.Header().Set("Content-Type", "image/png")
					e.Response.Header().Set("Cache-Control", cacheControl)
					e.Response.Header().Set("X-Content-Type-Options", "nosniff")
					return e.Blob(http.StatusOK, "image/png", cached)
				}
			}

			fsys, err := e.App.NewFilesystem()
			if err != nil {
				return e.InternalServerError("failed to open media storage", err)
			}
			defer fsys.Close()

			reader, err := fsys.GetReader(record.BaseFilesPath() + "/" + filename)
			if err != nil {
				return e.NotFoundError("media file not found", err)
			}
			defer reader.Close()

			if media.IsWebP(filename) {
				pngBytes, err := media.ConvertWebPToPNG(reader)
				if err != nil {
					return e.InternalServerError("failed to convert webp media", err)
				}
				cache.set(cacheKey, pngBytes)
				e.Response.Header().Set("Cache-Control", cacheControl)
				e.Response.Header().Set("X-Content-Type-Options", "nosniff")
				return e.Blob(http.StatusOK, "image/png", pngBytes)
			}

			contentType := emailMediaExt[strings.ToLower(path.Ext(filename))]
			data, err := io.ReadAll(io.LimitReader(reader, 10*1024*1024+1))
			if err != nil || len(data) > 10*1024*1024 {
				return e.InternalServerError("failed to read media file", err)
			}
			e.Response.Header().Set("Cache-Control", cacheControl)
			e.Response.Header().Set("X-Content-Type-Options", "nosniff")
			return e.Blob(http.StatusOK, contentType, data)
		})
		return se.Next()
	})
}
