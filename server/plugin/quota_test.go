package plugin

import (
	"context"
	"errors"
	"testing"
)

type fakeQuotaChecker struct {
	err error
}

func (f fakeQuotaChecker) Check(_ context.Context, _ uint, _ string, _ int64) error {
	return f.err
}

type ptrQuotaChecker struct {
	err error
}

func (p *ptrQuotaChecker) Check(_ context.Context, _ uint, _ string, _ int64) error {
	return p.err
}

func ctxWithChecker(err error) *Context {
	return &Context{
		Lookup: func(name string) (any, bool) {
			if name == ServiceQuotaChecker {
				return QuotaChecker(fakeQuotaChecker{err: err}), true
			}
			return nil, false
		},
	}
}

func TestCheckQuota(t *testing.T) {
	t.Parallel()
	customErr := errors.New("quota backend timeout")
	for _, tc := range []struct {
		name   string
		ctx    *Context
		metric string
		want   error
	}{
		{"no checker fails closed", &Context{}, "links", ErrQuotaUnavailable},
		{"nil context fails closed", nil, "links", ErrQuotaUnavailable},
		{"nil lookup fails closed", &Context{Lookup: nil}, "links", ErrQuotaUnavailable},
		{
			"missing service fails closed",
			&Context{Lookup: func(string) (any, bool) { return nil, false }},
			"links",
			ErrQuotaUnavailable,
		},
		{
			"wrong service type fails closed",
			&Context{Lookup: func(string) (any, bool) { return struct{}{}, true }},
			"links",
			ErrQuotaUnavailable,
		},
		{
			"untyped nil service fails closed",
			&Context{Lookup: func(string) (any, bool) { return nil, true }},
			"links",
			ErrQuotaUnavailable,
		},
		{
			"typed nil checker fails closed",
			&Context{Lookup: func(name string) (any, bool) {
				if name == ServiceQuotaChecker {
					var c *ptrQuotaChecker
					return QuotaChecker(c), true
				}
				return nil, false
			}},
			"links",
			ErrQuotaUnavailable,
		},
		{"allowed", ctxWithChecker(nil), "links", nil},
		{"exceeded", ctxWithChecker(ErrQuotaExceeded), "links", ErrQuotaExceeded},
		{"unavailable", ctxWithChecker(ErrQuotaUnavailable), "mailOutPerMonth", ErrQuotaUnavailable},
		{"checker error unchanged", ctxWithChecker(customErr), "links", customErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := CheckQuota(tc.ctx, context.Background(), 1, tc.metric, 1); !errors.Is(err, tc.want) {
				t.Errorf("CheckQuota() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestCheckQuotaPassesArguments(t *testing.T) {
	t.Parallel()
	type ctxKey struct{}
	wantCtx := context.WithValue(context.Background(), ctxKey{}, "req-1")
	wantErr := errors.New("limit hit")

	var gotCtx context.Context
	var gotOrg uint
	var gotMetric string
	var gotN int64
	rec := &Context{
		Lookup: func(name string) (any, bool) {
			if name != ServiceQuotaChecker {
				return nil, false
			}
			return QuotaChecker(recordingChecker{
				onCheck: func(rctx context.Context, orgID uint, metric string, n int64) {
					gotCtx, gotOrg, gotMetric, gotN = rctx, orgID, metric, n
				},
				err: wantErr,
			}), true
		},
	}
	err := CheckQuota(rec, wantCtx, 42, "customDomains", 3)
	if !errors.Is(err, wantErr) {
		t.Fatalf("want %v, got %v", wantErr, err)
	}
	if gotCtx != wantCtx || gotOrg != 42 || gotMetric != "customDomains" || gotN != 3 {
		t.Errorf("arguments not passed through: ctx=%v org=%d metric=%q n=%d", gotCtx, gotOrg, gotMetric, gotN)
	}
}

type recordingChecker struct {
	onCheck func(rctx context.Context, orgID uint, metric string, n int64)
	err     error
}

func (r recordingChecker) Check(rctx context.Context, orgID uint, metric string, n int64) error {
	r.onCheck(rctx, orgID, metric, n)
	return r.err
}
