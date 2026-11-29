package plugin

import (
	"context"
	"testing"
)

func TestCapabilityStoreRoundTrip(t *testing.T) {
	ctx := WithCapabilityStore(context.Background())
	store := CapabilityStoreFromContext(ctx)
	if store == nil {
		t.Fatal("WithCapabilityStore did not attach a store")
	}
	if _, ok := store.Get(7); ok {
		t.Fatal("a fresh store returned an entry")
	}
	store.Put(7, map[string]bool{"demo": true})
	set, ok := store.Get(7)
	if !ok || !set["demo"] {
		t.Fatalf("Get(7) = (%v, %v), want the stored set", set, ok)
	}
	if CapabilityStoreFromContext(context.Background()) != nil {
		t.Fatal("a plain context exposed a capability store")
	}
	var nilCtx context.Context
	if CapabilityStoreFromContext(nilCtx) != nil {
		t.Fatal("a nil context exposed a capability store")
	}
	if WithCapabilityStore(nilCtx) != nil {
		t.Fatal("WithCapabilityStore(nil) did not return nil")
	}
}
