package plugin

import (
	"strings"
	"testing"
)

type testGreeter interface{ Greet() string }

type greeterImpl struct{}

func (greeterImpl) Greet() string { return "hi" }

func testContext(reg *Registry) *Context {
	return &Context{Provide: reg.Provide, Lookup: reg.Lookup}
}

func TestRegistryProvideLookupRoundtrip(t *testing.T) {
	reg := NewRegistry()
	ctx := testContext(reg)

	ctx.Provide("hello.greeter", greeterImpl{})

	svc, ok := ctx.Lookup("hello.greeter")
	if !ok {
		t.Fatal("Lookup returned false for a provided service")
	}
	if _, isGreeter := svc.(testGreeter); !isGreeter {
		t.Fatalf("Lookup returned %T, want greeterImpl", svc)
	}
	if err := reg.Err(); err != nil {
		t.Fatalf("Err() = %v, want nil", err)
	}
}

func TestLookupBeforeProvideReturnsFalse(t *testing.T) {
	ctx := testContext(NewRegistry())

	if _, ok := ctx.Lookup("billing.issuer"); ok {
		t.Fatal("Lookup returned true for a never-provided name")
	}
	if _, ok := LookupAs[testGreeter](ctx, "billing.issuer"); ok {
		t.Fatal("LookupAs returned true for a never-provided name")
	}
}

func TestLookupAsSuccessAndTypeMismatch(t *testing.T) {
	ctx := testContext(NewRegistry())
	ctx.Provide("hello.greeter", greeterImpl{})

	g, ok := LookupAs[testGreeter](ctx, "hello.greeter")
	if !ok {
		t.Fatal("LookupAs[testGreeter] returned false for a provided service")
	}
	if got := g.Greet(); got != "hi" {
		t.Fatalf("Greet() = %q, want %q", got, "hi")
	}

	if s, ok := LookupAs[string](ctx, "hello.greeter"); ok || s != "" {
		t.Fatalf("LookupAs[string] = (%q, %v), want (\"\", false)", s, ok)
	}
}

func TestLookupAsNilContextAndNilLookup(t *testing.T) {
	if _, ok := LookupAs[testGreeter](nil, "x"); ok {
		t.Fatal("LookupAs on nil Context returned true")
	}
	if _, ok := LookupAs[testGreeter](&Context{}, "x"); ok {
		t.Fatal("LookupAs on Context without Lookup returned true")
	}
}

func TestDuplicateProvideFailsLoudly(t *testing.T) {
	reg := NewRegistry()
	ctx := testContext(reg)

	ctx.Provide("hello.greeter", greeterImpl{})
	ctx.Provide("hello.greeter", "impostor")

	err := reg.Err()
	if err == nil {
		t.Fatal("Err() = nil after duplicate Provide, want error")
		return
	}
	if !strings.Contains(err.Error(), `"hello.greeter"`) {
		t.Fatalf("Err() = %v, want it to name the colliding service", err)
	}

	svc, ok := ctx.Lookup("hello.greeter")
	if !ok {
		t.Fatal("service vanished after duplicate Provide")
	}
	if _, isGreeter := svc.(testGreeter); !isGreeter {
		t.Fatalf("duplicate Provide overwrote the original: got %T", svc)
	}
}

func TestLookupServiceAsAbsentMismatchAndSuccess(t *testing.T) {
	reg := NewRegistry()
	reg.Provide(ServiceMessagingSend, MessagingSender(func(orgID uint, to, subject, htmlBody, textBody string) error {
		return nil
	}))

	if fn, ok := LookupServiceAs[MessagingSender](reg.Lookup, ServiceEventsDispatch); ok || fn != nil {
		t.Fatalf("LookupServiceAs for absent service = (%v, %v), want (nil, false)", fn, ok)
	}
	if fn, ok := LookupServiceAs[UsageMeter](reg.Lookup, ServiceMessagingSend); ok || fn != nil {
		t.Fatalf("LookupServiceAs with mismatched type = (%v, %v), want (nil, false)", fn, ok)
	}
	fn, ok := LookupServiceAs[MessagingSender](reg.Lookup, ServiceMessagingSend)
	if !ok || fn == nil {
		t.Fatal("LookupServiceAs[MessagingSender] returned false for a MessagingSender-provided service")
	}
	if fn, ok := LookupServiceAs[MessagingSender](nil, ServiceMessagingSend); ok || fn != nil {
		t.Fatalf("LookupServiceAs with nil lookup = (%v, %v), want (nil, false)", fn, ok)
	}
}

func TestLookupAsMatchesLookupServiceAs(t *testing.T) {
	ctx := testContext(NewRegistry())
	ctx.Provide(ServiceMessagingSend, MessagingSender(func(orgID uint, to, subject, htmlBody, textBody string) error {
		return nil
	}))

	if fn, ok := LookupAs[MessagingSender](ctx, ServiceMessagingSend); !ok || fn == nil {
		t.Fatal("LookupAs[MessagingSender] failed for a MessagingSender-provided service")
		return
	}
	if fn, ok := LookupAs[MessagingSender](ctx, ServiceEventsDispatch); ok || fn != nil {
		t.Fatalf("LookupAs for absent service = (%v, %v), want (nil, false)", fn, ok)
	}
	if fn, ok := LookupAs[UsageMeter](ctx, ServiceMessagingSend); ok || fn != nil {
		t.Fatalf("LookupAs with mismatched type = (%v, %v), want (nil, false)", fn, ok)
	}
}

func TestMessagingHeaderSenderRoundTripsAndRejectsBareFunc(t *testing.T) {
	var gotHeaders map[string]string
	reg := NewRegistry()
	reg.Provide(ServiceMessagingSendWithHeaders, MessagingHeaderSender(func(orgID uint, to, subject, htmlBody, textBody string, headers map[string]string) error {
		gotHeaders = headers
		return nil
	}))
	fn, ok := LookupServiceAs[MessagingHeaderSender](reg.Lookup, ServiceMessagingSendWithHeaders)
	if !ok || fn == nil {
		t.Fatal("MessagingHeaderSender did not resolve under ServiceMessagingSendWithHeaders")
	}
	if err := fn(1, "a@example.com", "hi", "<p>hi</p>", "hi", map[string]string{"List-Unsubscribe": "<https://example.com/u>"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotHeaders["List-Unsubscribe"] != "<https://example.com/u>" {
		t.Fatalf("headers = %v, want List-Unsubscribe preserved", gotHeaders)
	}

	bare := NewRegistry()
	bare.Provide(ServiceMessagingSendWithHeaders, func(orgID uint, to, subject, htmlBody, textBody string, headers map[string]string) error {
		return nil
	})
	if _, ok := LookupServiceAs[MessagingHeaderSender](bare.Lookup, ServiceMessagingSendWithHeaders); ok {
		t.Fatal("bare func resolved as MessagingHeaderSender")
	}
	if _, ok := LookupServiceAs[MessagingSender](reg.Lookup, ServiceMessagingSendWithHeaders); ok {
		t.Fatal("MessagingHeaderSender resolved as MessagingSender")
	}
	if _, ok := LookupServiceAs[func(uint, string, string, string, string, map[string]string) error](reg.Lookup, ServiceMessagingSendWithHeaders); ok {
		t.Fatal("MessagingHeaderSender resolved as a bare func")
	}
}
