package plugin

import "testing"

func TestCollectUnscopedDeclarationsSlices(t *testing.T) {
	for _, name := range []string{"ai slice", "geo slice", "collect more"} {
		t.Run(name, func(t *testing.T) {
			assertUnscopedSliceSemantics(t)
		})
	}
}
