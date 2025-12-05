package apis

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

const (
	cacheScopeRecordsList = "list"
	cacheScopeRecordView  = "view"
)

func canUseCollectionCache(app core.App, collection *core.Collection) bool {
	if app == nil || collection == nil {
		return false
	}

	service := app.CacheService()
	if service == nil || !service.Enabled() {
		return false
	}

	return collection.Cache.Enabled && collection.Cache.TTL > 0
}

func collectionCacheTTL(collection *core.Collection) time.Duration {
	ttl := collection.Cache.TTL
	if ttl <= 0 {
		ttl = 60
	}

	return time.Duration(ttl) * time.Second
}

func buildCollectionCacheKey(collection *core.Collection, info *core.RequestInfo, e *core.RequestEvent, scope string) (string, error) {
	payload := map[string]any{
		"collection": collection.Id,
		"scope":      scope,
		"path":       e.Request.URL.Path,
		"query":      e.Request.URL.RawQuery,
		"method":     e.Request.Method,
		"ip":         e.RealIP(),
	}

	if info != nil {
		payload["context"] = info.Context
		payload["superuser"] = info.HasSuperuserAuth()

		if info.Auth != nil {
			payload["authId"] = info.Auth.Id
			if info.Auth.Collection() != nil {
				payload["authCollectionId"] = info.Auth.Collection().Id
			}
		}

		if len(info.Headers) > 0 {
			payload["headers"] = normalizeHeaders(info.Headers)
		}
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:])

	return core.BuildRecordCacheKey(collection.Id, scope, hash), nil
}

func normalizeHeaders(headers map[string]string) [][2]string {
	if len(headers) == 0 {
		return nil
	}

	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	pairs := make([][2]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, [2]string{key, headers[key]})
	}

	return pairs
}
