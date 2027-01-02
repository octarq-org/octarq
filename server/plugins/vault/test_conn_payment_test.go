package vault

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"
)

func generateTestRSAKeypair(t *testing.T) (*rsa.PrivateKey, string, string, string, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	privDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal rsa private key: %v", err)
	}
	privPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER}))

	pkixDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("marshal pkix public key: %v", err)
	}
	pkixPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pkixDER}))

	pkcs1DER := x509.MarshalPKCS1PublicKey(&key.PublicKey)
	pkcs1PEM := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: pkcs1DER}))

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "wechatpay-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create rsa certificate: %v", err)
	}
	certPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}))

	return key, privPEM, pkixPEM, pkcs1PEM, certPEM
}

func generateTestEd25519PEMs(t *testing.T) (string, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate ed25519 key: %v", err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatalf("marshal ed25519 public key: %v", err)
	}
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "ed25519-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, priv)
	if err != nil {
		t.Fatalf("create ed25519 certificate: %v", err)
	}
	certPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}))

	return pubPEM, certPEM
}

func TestSchemasCatalogPaymentProviders(t *testing.T) {
	var paymentCat *CategorySchema
	for _, cat := range SchemasCatalog() {
		if cat.Key == "payment" {
			c := cat
			paymentCat = &c
			break
		}
	}
	if paymentCat == nil {
		t.Fatal("payment category not found in SchemasCatalog")
	}

	providers := map[string]ProviderSchema{}
	for _, p := range paymentCat.Providers {
		providers[p.ID] = p
	}

	wechat, ok := providers["wechat"]
	if !ok {
		t.Fatal("wechat provider missing from payment category")
	}
	fieldIdx := map[string]int{}
	fields := map[string]SchemaField{}
	for i, f := range wechat.Fields {
		fieldIdx[f.Key] = i
		fields[f.Key] = f
	}
	privIdx, hasPriv := fieldIdx["privateKey"]
	pubIDIdx, hasPubID := fieldIdx["wechatPayPublicKeyId"]
	pubPEMIdx, hasPubPEM := fieldIdx["wechatPayPublicKey"]
	if !hasPriv || !hasPubID || !hasPubPEM {
		t.Fatalf("wechat missing expected fields: %+v", wechat.Fields)
	}
	if pubIDIdx <= privIdx || pubPEMIdx <= pubIDIdx {
		t.Fatalf("expected public key fields after privateKey: priv=%d pubID=%d pubPEM=%d", privIdx, pubIDIdx, pubPEMIdx)
	}
	if !fields["wechatPayPublicKeyId"].NonSecret || fields["wechatPayPublicKeyId"].Secret {
		t.Fatalf("wechatPayPublicKeyId must be non-secret: %+v", fields["wechatPayPublicKeyId"])
	}
	if !fields["wechatPayPublicKey"].NonSecret || fields["wechatPayPublicKey"].Secret {
		t.Fatalf("wechatPayPublicKey must be non-secret: %+v", fields["wechatPayPublicKey"])
	}

	yungou, ok := providers["yungou"]
	if !ok || !yungou.Testable || yungou.ItemType != "integration" || yungou.ProviderType != "payment" {
		t.Fatalf("unexpected yungou schema: %+v", yungou)
	}
	if len(yungou.Fields) != 3 {
		t.Fatalf("expected 3 fields for yungou, got %d", len(yungou.Fields))
	}

	manual, ok := providers["manual"]
	if !ok || !manual.Testable || manual.ItemType != "integration" || manual.ProviderType != "payment" {
		t.Fatalf("unexpected manual schema: %+v", manual)
	}
	if len(manual.Fields) != 5 {
		t.Fatalf("expected 5 fields for manual, got %d", len(manual.Fields))
	}
}

func TestTestVaultItemWeChat(t *testing.T) {
	p, _, _ := setupVaultTest(t)
	ctx := context.Background()
	item := VaultItem{ItemType: "integration", ProviderType: "payment", Provider: "wechat"}
	_, privPEM, pkixPEM, pkcs1PEM, certPEM := generateTestRSAKeypair(t)
	edPubPEM, edCertPEM := generateTestEd25519PEMs(t)
	validKey := "0123456789abcdef0123456789abcdef"

	base := func() map[string]any {
		return map[string]any{
			"mchId":      "1900000109",
			"secretKey":  validKey,
			"serialNo":   "SERIAL1234567890",
			"privateKey": privPEM,
		}
	}

	t.Run("platform cert mode succeeds", func(t *testing.T) {
		ok, msg := p.testVaultItem(ctx, item, base())
		if !ok {
			t.Fatalf("expected success, got: %s", msg)
		}
	})

	for _, tc := range []struct {
		name string
		pub  string
	}{
		{name: "pkix public key", pub: pkixPEM},
		{name: "pkcs1 public key", pub: pkcs1PEM},
		{name: "x509 rsa certificate", pub: certPEM},
	} {
		t.Run("public key mode "+tc.name, func(t *testing.T) {
			payload := base()
			payload["wechatPayPublicKeyId"] = "PUB_KEY_ID_0123456789"
			payload["wechatPayPublicKey"] = tc.pub
			ok, msg := p.testVaultItem(ctx, item, payload)
			if !ok {
				t.Fatalf("expected success, got: %s", msg)
			}
		})
	}

	for _, tc := range []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "missing mchId", mutate: func(m map[string]any) { delete(m, "mchId") }},
		{name: "missing secretKey", mutate: func(m map[string]any) { delete(m, "secretKey") }},
		{name: "missing serialNo", mutate: func(m map[string]any) { delete(m, "serialNo") }},
		{name: "missing privateKey", mutate: func(m map[string]any) { delete(m, "privateKey") }},
		{name: "short secretKey", mutate: func(m map[string]any) { m["secretKey"] = "too-short" }},
		{name: "long secretKey", mutate: func(m map[string]any) { m["secretKey"] = validKey + "x" }},
		{name: "invalid privateKey PEM", mutate: func(m map[string]any) { m["privateKey"] = "not-pem" }},
		{name: "only public key ID", mutate: func(m map[string]any) { m["wechatPayPublicKeyId"] = "PUB_KEY_ID_1" }},
		{name: "only public key PEM", mutate: func(m map[string]any) { m["wechatPayPublicKey"] = pkixPEM }},
		{name: "invalid public key PEM", mutate: func(m map[string]any) {
			m["wechatPayPublicKeyId"] = "PUB_KEY_ID_1"
			m["wechatPayPublicKey"] = "not-pem"
		}},
		{name: "garbage DER in public key PEM", mutate: func(m map[string]any) {
			m["wechatPayPublicKeyId"] = "PUB_KEY_ID_1"
			m["wechatPayPublicKey"] = string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: []byte("garbage")}))
		}},
		{name: "non-RSA ed25519 public key", mutate: func(m map[string]any) {
			m["wechatPayPublicKeyId"] = "PUB_KEY_ID_1"
			m["wechatPayPublicKey"] = edPubPEM
		}},
		{name: "non-RSA ed25519 certificate", mutate: func(m map[string]any) {
			m["wechatPayPublicKeyId"] = "PUB_KEY_ID_1"
			m["wechatPayPublicKey"] = edCertPEM
		}},
	} {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			payload := base()
			tc.mutate(payload)
			ok, _ := p.testVaultItem(ctx, item, payload)
			if ok {
				t.Fatalf("expected failure for %s", tc.name)
			}
		})
	}
}

func TestTestVaultItemYunGouAndManual(t *testing.T) {
	p, _, _ := setupVaultTest(t)
	ctx := context.Background()

	yungou := VaultItem{ItemType: "integration", ProviderType: "payment", Provider: "yungou"}
	if ok, msg := p.testVaultItem(ctx, yungou, map[string]any{"mchId": "123", "secretKey": "k"}); !ok {
		t.Fatalf("expected yungou success, got: %s", msg)
	}
	for _, tc := range []struct {
		name    string
		payload map[string]any
	}{
		{name: "missing mchId", payload: map[string]any{"secretKey": "k"}},
		{name: "missing secretKey", payload: map[string]any{"mchId": "123"}},
	} {
		if ok, _ := p.testVaultItem(ctx, yungou, tc.payload); ok {
			t.Fatalf("yungou expected failure for %s", tc.name)
		}
	}

	manual := VaultItem{ItemType: "integration", ProviderType: "payment", Provider: "manual"}
	if ok, msg := p.testVaultItem(ctx, manual, map[string]any{
		"bankName":    "Example Bank",
		"accountName": "Octarq Inc",
		"accountNo":   "000111222333",
	}); !ok {
		t.Fatalf("expected manual success, got: %s", msg)
	}
	for _, tc := range []struct {
		name    string
		payload map[string]any
	}{
		{name: "missing bankName", payload: map[string]any{"accountName": "Octarq", "accountNo": "1"}},
		{name: "missing accountName", payload: map[string]any{"bankName": "Bank", "accountNo": "1"}},
		{name: "missing accountNo", payload: map[string]any{"bankName": "Bank", "accountName": "Octarq"}},
	} {
		if ok, _ := p.testVaultItem(ctx, manual, tc.payload); ok {
			t.Fatalf("manual expected failure for %s", tc.name)
		}
	}
}
