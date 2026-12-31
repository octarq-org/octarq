package replicatest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/auth"
	"github.com/octarq-org/octarq/server/internal/cache"
	"github.com/octarq-org/octarq/server/internal/crypto"
	"github.com/octarq-org/octarq/server/internal/db"
)

type sharedCache struct {
	mu     sync.Mutex
	values map[string]string
}

func newSharedCache() *sharedCache {
	return &sharedCache{values: map[string]string{}}
}

func (c *sharedCache) Get(_ context.Context, key string, dst any) bool {
	c.mu.Lock()
	raw, ok := c.values[key]
	c.mu.Unlock()
	if !ok {
		return false
	}
	return json.Unmarshal([]byte(raw), dst) == nil
}

func (c *sharedCache) Set(_ context.Context, key string, val any, _ time.Duration) error {
	raw, err := json.Marshal(val)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.values[key] = string(raw)
	c.mu.Unlock()
	return nil
}

func (c *sharedCache) Delete(_ context.Context, key string) error {
	c.mu.Lock()
	delete(c.values, key)
	c.mu.Unlock()
	return nil
}

func (c *sharedCache) IsRedis() bool { return true }

var _ cache.Cache = (*sharedCache)(nil)

func TestLoginSessionIsAcceptedAndRevokedAcrossReplicas(t *testing.T) {
	cfg := &config.Config{
		DBDriver:  "sqlite",
		DBDSN:     filepath.Join(t.TempDir(), "replicas.db"),
		SecretKey: "0123456789abcdef0123456789abcdef",
	}
	writer, err := db.Open(cfg)
	if err != nil {
		t.Fatalf("open writer replica: %v", err)
	}
	if err := db.Migrate(writer); err != nil {
		t.Fatalf("migrate shared database: %v", err)
	}
	reader, err := db.Open(cfg)
	if err != nil {
		t.Fatalf("open reader replica: %v", err)
	}
	shared := newSharedCache()
	replicaA := auth.New(cfg, crypto.New(cfg.SecretKey)).WithDB(writer).WithCache(shared)
	replicaB := auth.New(cfg, crypto.New(cfg.SecretKey)).WithDB(reader).WithCache(shared)

	loginReq := httptest.NewRequest("POST", "/api/auth/login", nil)
	loginRec := httptest.NewRecorder()
	replicaA.SetSession(loginRec, loginReq, 42, 7)
	if len(loginRec.Result().Cookies()) == 0 {
		t.Fatal("login did not issue a session cookie")
	}

	requestA := httptest.NewRequest("GET", "/api/me", nil)
	for _, cookie := range loginRec.Result().Cookies() {
		requestA.AddCookie(cookie)
	}
	handler := replicaB.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := replicaB.UserID(r); got != 42 {
			t.Fatalf("replica B user = %d, want 42", got)
		}
		if got := replicaB.OrgID(r); got != 7 {
			t.Fatalf("replica B org = %d, want 7", got)
		}
		_, _ = w.Write([]byte("ok"))
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, requestA)
	if rec.Code != http.StatusOK {
		t.Fatalf("replica B rejected the replica A session: %d", rec.Code)
	}

	clearReq := httptest.NewRequest("POST", "/api/auth/logout", nil)
	for _, cookie := range loginRec.Result().Cookies() {
		clearReq.AddCookie(cookie)
	}
	replicaB.Clear(clearReq, httptest.NewRecorder())

	afterReq := httptest.NewRequest("GET", "/api/me", nil)
	for _, cookie := range loginRec.Result().Cookies() {
		afterReq.AddCookie(cookie)
	}
	afterRec := httptest.NewRecorder()
	handler.ServeHTTP(afterRec, afterReq)
	if afterRec.Code != http.StatusUnauthorized {
		t.Fatalf("replica B still accepted a revoked session: %d", afterRec.Code)
	}
}
