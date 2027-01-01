package plugin

import (
	"context"
	"reflect"
)

func CheckQuota(ctx *Context, rctx context.Context, orgID uint, metric string, n int64) error {
	checker, ok := LookupAs[QuotaChecker](ctx, ServiceQuotaChecker)
	if !ok || isNilQuotaChecker(checker) {
		return ErrQuotaUnavailable
	}
	return checker.Check(rctx, orgID, metric, n)
}

func isNilQuotaChecker(checker QuotaChecker) bool {
	if checker == nil {
		return true
	}
	v := reflect.ValueOf(checker)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}
