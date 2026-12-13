package plugin

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNewLocalStorageService(t *testing.T) {
	tmp := t.TempDir()
	svc := newLocalStorageServiceAt(t, tmp, nil, "https://example.com")
	if svc.baseURL != "https://example.com" {
		t.Errorf("expected baseURL https://example.com, got %s", svc.baseURL)
	}

	_, err := NewLocalStorageService("", nil, "")
	mustErr(t, err, "empty baseDir")

	fileAsDir := filepath.Join(tmp, "existing-file")
	mustNoErr(t, os.WriteFile(fileAsDir, []byte("not-a-dir"), 0644), "write file")
	_, err = NewLocalStorageService(fileAsDir, nil, "")
	mustErr(t, err, "baseDir is an existing file")
}

func TestLocalStorageService_PutGetDeleteStat(t *testing.T) {
	tmp := t.TempDir()
	svc := newLocalStorageServiceAt(t, tmp, []byte("test-secret"), "")

	ctx := context.Background()
	key := "avatars/user-123.png"
	content := []byte("fake-image-binary-data")

	if _, err := svc.StatObject(ctx, key); err != ErrStorageObjectNotFound {
		t.Fatalf("expected ErrStorageObjectNotFound, got %v", err)
	}

	if _, err := svc.GetObject(ctx, key); err != ErrStorageObjectNotFound {
		t.Fatalf("expected ErrStorageObjectNotFound, got %v", err)
	}

	mustNoErr(t, svc.PutObject(ctx, key, bytes.NewReader(content), 0, "image/png"), "PutObject")

	info, err := svc.StatObject(ctx, key)
	mustNoErr(t, err, "StatObject")
	if info.Size != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), info.Size)
	}
	if info.Key != key {
		t.Errorf("expected key %s, got %s", key, info.Key)
	}
	if info.LastModified.IsZero() {
		t.Error("expected non-zero last modified")
	}

	rc, err := svc.GetObject(ctx, key)
	mustNoErr(t, err, "GetObject")
	defer rc.Close()

	readBack, err := io.ReadAll(rc)
	mustNoErr(t, err, "read back")
	if string(readBack) != string(content) {
		t.Fatalf("content mismatch: got %s, want %s", readBack, content)
	}

	content2 := []byte("updated-image-binary-data-extra-bytes")
	mustNoErr(t, svc.PutObject(ctx, key, bytes.NewReader(content2), int64(len(content2)), "image/png"), "PutObject with size")
	info2, err := svc.StatObject(ctx, key)
	if err != nil || info2.Size != int64(len(content2)) {
		t.Fatalf("expected updated size %d, got %v (err=%v)", len(content2), info2, err)
	}

	if err := svc.PutObject(ctx, key, nil, 0, ""); err == nil {
		t.Fatal("expected error for nil reader")
	}

	errReader := &failingReader{err: errors.New("read fault")}
	if err := svc.PutObject(ctx, "fault.txt", errReader, 0, ""); err == nil {
		t.Fatal("expected error for failing reader")
	}

	mustNoErr(t, os.WriteFile(filepath.Join(tmp, "blocker"), []byte("file"), 0644), "write blocker")
	if err := svc.PutObject(ctx, "blocker/child.txt", strings.NewReader("data"), 0, ""); err == nil {
		t.Fatal("expected error when directory collides with file")
	}

	mustNoErr(t, svc.DeleteObject(ctx, key), "DeleteObject")

	if _, err := svc.StatObject(ctx, key); err != ErrStorageObjectNotFound {
		t.Fatalf("expected ErrStorageObjectNotFound after delete, got %v", err)
	}

	mustNoErr(t, svc.DeleteObject(ctx, key), "idempotent DeleteObject")
}

func TestLocalStorageService_PathTraversal(t *testing.T) {
	svc := newLocalStorageService(t, nil, "")
	ctx := context.Background()

	traversalKeys := []string{
		"",
		" ",
		".",
		"/",
		"\\",
		"../evil.txt",
		"/etc/passwd",
		"c:/windows/win.ini",
		"a/../../b.txt",
		"foo/bar/../../../escaped.txt",
	}

	type storageOp struct {
		name string
		op   func(k string) error
	}
	ops := []storageOp{
		{"PutObject", func(k string) error { return svc.PutObject(ctx, k, strings.NewReader("bad"), 0, "") }},
		{"GetObject", func(k string) error { _, err := svc.GetObject(ctx, k); return err }},
		{"DeleteObject", func(k string) error { return svc.DeleteObject(ctx, k) }},
		{"StatObject", func(k string) error { _, err := svc.StatObject(ctx, k); return err }},
		{"PresignPutURL", func(k string) error { _, err := svc.PresignPutURL(ctx, k, time.Minute); return err }},
		{"PresignGetURL", func(k string) error { _, err := svc.PresignGetURL(ctx, k, time.Minute); return err }},
	}

	for _, k := range traversalKeys {
		for _, op := range ops {
			if err := op.op(k); err == nil {
				t.Errorf("%s accepted dangerous key %q", op.name, k)
			}
		}
	}
}

func TestLocalStorageService_PresignedURLs(t *testing.T) {
	secret := []byte("signing-secret-key-12345")
	svc := newLocalStorageService(t, secret, "https://cdn.example.com")
	ctx := context.Background()

	key := "docs/contract.pdf"

	putURL, err := svc.PresignPutURL(ctx, key, 0)
	if err != nil {
		t.Fatalf("PresignPutURL failed: %v", err)
	}
	if !strings.HasPrefix(putURL, "https://cdn.example.com/api/storage/local?") {
		t.Fatalf("unexpected URL prefix: %s", putURL)
	}

	parsed, err := url.Parse(putURL)
	if err != nil {
		t.Fatalf("parse URL: %v", err)
	}
	q := parsed.Query()
	if q.Get("action") != "put" || q.Get("key") != key {
		t.Fatalf("query mismatch: %v", q)
	}
	exp, _ := strconv.ParseInt(q.Get("expires"), 10, 64)
	sig := q.Get("sig")

	pastExp := time.Now().Add(-1 * time.Minute).Unix()
	pastSig := svc.sign("put", key, pastExp)

	for _, tc := range []struct {
		name   string
		action string
		key    string
		exp    int64
		sig    string
		want   bool
	}{
		{"valid put", "put", key, exp, sig, true},
		{"wrong action", "get", key, exp, sig, false},
		{"wrong key", "put", "other-key", exp, sig, false},
		{"tampered sig", "put", key, exp, sig + "bad", false},
		{"expired", "put", key, pastExp, pastSig, false},
	} {
		if got := svc.VerifyPresignedURL(tc.action, tc.key, tc.exp, tc.sig); got != tc.want {
			t.Errorf("%s: VerifyPresignedURL = %v, want %v", tc.name, got, tc.want)
		}
	}

	svcNoBase := newLocalStorageService(t, secret, "")
	getURL, err := svcNoBase.PresignGetURL(ctx, key, 30*time.Minute)
	if err != nil {
		t.Fatalf("PresignGetURL failed: %v", err)
	}
	if !strings.HasPrefix(getURL, "/api/storage/local?") {
		t.Fatalf("expected relative URL when baseURL empty, got %s", getURL)
	}
}

func TestGetStorageService_ContextLookup(t *testing.T) {
	if _, ok := GetStorageService(nil); ok {
		t.Fatal("expected false for nil context")
	}

	reg := NewRegistry()
	ctx := &Context{
		Provide: reg.Provide,
		Lookup:  reg.Lookup,
	}
	if _, ok := GetStorageService(ctx); ok {
		t.Fatal("expected false when service not registered")
	}

	svc := newLocalStorageService(t, nil, "")
	ctx.Provide(ServiceStorage, StorageService(svc))

	resolved, ok := GetStorageService(ctx)
	if !ok || resolved == nil {
		t.Fatal("failed to resolve registered StorageService")
	}
}

type failingReader struct {
	err error
}

func (r *failingReader) Read(p []byte) (n int, err error) {
	return 0, r.err
}
