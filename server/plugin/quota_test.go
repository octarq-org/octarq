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
	for _, tc := range []struct {
		name   string
		ctx    *Context
		metric string
		want   error
	}{
		{"no checker allows", &Context{}, "links", nil},
		{"nil context allows", nil, "links", nil},
		{"nil lookup allows", &Context{Lookup: nil}, "links", nil},
		{"exceeded", ctxWithChecker(ErrQuotaExceeded), "links", ErrQuotaExceeded},
		{"unavailable", ctxWithChecker(ErrQuotaUnavailable), "mailOutPerMonth", ErrQuotaUnavailable},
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
	var gotOrg uint
	var gotMetric string
	var gotN int64
	rec := &Context{
		Lookup: func(name string) (any, bool) {
			return QuotaChecker(recordingChecker{onCheck: func(orgID uint, metric string, n int64) {
				gotOrg, gotMetric, gotN = orgID, metric, n
			}}), true
		},
	}
	if err := CheckQuota(rec, context.Background(), 42, "customDomains", 3); err != nil {
		t.Fatalf("want nil, got %v", err)
	}
	if gotOrg != 42 || gotMetric != "customDomains" || gotN != 3 {
		t.Errorf("arguments not passed through: org=%d metric=%q n=%d", gotOrg, gotMetric, gotN)
	}
}

type recordingChecker struct {
	onCheck func(orgID uint, metric string, n int64)
}

func (r recordingChecker) Check(_ context.Context, orgID uint, metric string, n int64) error {
	r.onCheck(orgID, metric, n)
	return nil
}
