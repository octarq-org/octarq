package replicatest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/auth"
	"github.com/octarq-org/octarq/server/internal/cache"
	"github.com/octarq-org/octarq/server/internal/cron"
	"github.com/octarq-org/octarq/server/internal/crypto"
	"github.com/octarq-org/octarq/server/internal/db"
	"github.com/octarq-org/octarq/server/internal/queue"
)

func requireRedisURL(t *testing.T) string {
	t.Helper()
	redisURL := os.Getenv("OCTARQ_TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("set OCTARQ_TEST_REDIS_URL to run multi-replica Redis integration tests")
	}
	return redisURL
}

func TestPostgresRedisSessionAcrossReplicas(t *testing.T) {
	postgresDSN := os.Getenv("OCTARQ_TEST_POSTGRES_DSN")
	if postgresDSN == "" {
		t.Skip("set OCTARQ_TEST_POSTGRES_DSN and OCTARQ_TEST_REDIS_URL to run the multi-replica integration test")
	}
	redisURL := requireRedisURL(t)
	cfg := &config.Config{
		DBDriver:   "postgres",
		DBDSN:      postgresDSN,
		RedisURL:   redisURL,
		SecretKey:  "0123456789abcdef0123456789abcdef",
		StorageDir: filepath.Join(t.TempDir(), "storage"),
	}
	writer, err := db.Open(cfg)
	if err != nil {
		t.Fatalf("open writer replica: %v", err)
	}
	if err := db.Migrate(writer); err != nil {
		t.Fatalf("migrate shared postgres database: %v", err)
	}
	reader, err := db.Open(cfg)
	if err != nil {
		t.Fatalf("open reader replica: %v", err)
	}
	cacheA, err := cache.New(redisURL)
	if err != nil {
		t.Fatalf("open replica A cache: %v", err)
	}
	cacheB, err := cache.New(redisURL)
	if err != nil {
		t.Fatalf("open replica B cache: %v", err)
	}
	replicaA := auth.New(cfg, crypto.New(cfg.SecretKey)).WithDB(writer).WithCache(cacheA)
	replicaB := auth.New(cfg, crypto.New(cfg.SecretKey)).WithDB(reader).WithCache(cacheB)

	loginReq := httptest.NewRequest("POST", "/api/auth/login", nil)
	loginRec := httptest.NewRecorder()
	replicaA.SetSession(loginRec, loginReq, 42, 7)
	request := httptest.NewRequest("GET", "/api/me", nil)
	for _, cookie := range loginRec.Result().Cookies() {
		request.AddCookie(cookie)
	}
	handler := replicaB.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if replicaB.UserID(r) != 42 || replicaB.OrgID(r) != 7 {
			t.Fatalf("replica B identity = (%d,%d), want (42,7)", replicaB.UserID(r), replicaB.OrgID(r))
		}
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, request)
	if rec.Code != http.StatusOK {
		t.Fatalf("replica B rejected the replica A session: %d", rec.Code)
	}

	clearReq := httptest.NewRequest("POST", "/api/auth/logout", nil)
	for _, cookie := range loginRec.Result().Cookies() {
		clearReq.AddCookie(cookie)
	}
	replicaB.Clear(clearReq, httptest.NewRecorder())
	after := httptest.NewRequest("GET", "/api/me", nil)
	for _, cookie := range loginRec.Result().Cookies() {
		after.AddCookie(cookie)
	}
	afterRec := httptest.NewRecorder()
	handler.ServeHTTP(afterRec, after)
	if afterRec.Code != http.StatusUnauthorized {
		t.Fatalf("replica B still accepted a revoked session: %d", afterRec.Code)
	}
}

func TestRedisCronGuardExcludesAnotherReplica(t *testing.T) {
	redisURL := requireRedisURL(t)
	replicaA := cron.NewGuard(redisURL)
	replicaB := cron.NewGuard(redisURL)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	release, ok, err := replicaA.Acquire(ctx, "replica-test-"+t.Name(), time.Minute)
	if err != nil || !ok {
		t.Fatalf("replica A could not acquire the cron lock: ok=%v err=%v", ok, err)
	}
	if _, ok, err := replicaB.Acquire(ctx, "replica-test-"+t.Name(), time.Minute); err != nil || ok {
		t.Fatalf("replica B acquired a held cron lock: ok=%v err=%v", ok, err)
	}
	release()
	releaseB, ok, err := replicaB.Acquire(ctx, "replica-test-"+t.Name(), time.Minute)
	if err != nil || !ok {
		t.Fatalf("replica B could not acquire the released cron lock: ok=%v err=%v", ok, err)
	}
	releaseB()
}

func TestRedisQueueDeliversTaskToAnotherReplica(t *testing.T) {
	redisURL := requireRedisURL(t)
	producer, err := queue.New(redisURL)
	if err != nil {
		t.Fatalf("create producer queue: %v", err)
	}
	consumer, err := queue.New(redisURL)
	if err != nil {
		t.Fatalf("create consumer queue: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	done := make(chan string, 1)
	consumer.Register("replica_task", func(_ context.Context, payload []byte) error {
		done <- string(payload)
		return nil
	})
	if err := consumer.Start(ctx); err != nil {
		t.Fatalf("start consumer queue: %v", err)
	}
	if err := producer.Enqueue(ctx, "replica_task", []byte("from-replica-a")); err != nil {
		t.Fatalf("enqueue task: %v", err)
	}
	select {
	case got := <-done:
		if got != "from-replica-a" {
			t.Fatalf("consumer payload = %q, want from-replica-a", got)
		}
	case <-ctx.Done():
		t.Fatal("the consumer replica did not receive the queued task")
	}
}
