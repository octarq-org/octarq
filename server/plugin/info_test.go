package plugin

import "testing"

var validCategoryTones = map[string]bool{
	"default":   true,
	"info":      true,
	"success":   true,
	"warning":   true,
	"danger":    true,
	"review":    true,
	"secondary": true,
	"outline":   true,
}

func TestPluginCategoriesMatchValidCategories(t *testing.T) {
	cats := PluginCategories()
	if len(cats) != len(ValidCategories) {
		t.Fatalf("PluginCategories has %d entries, ValidCategories has %d", len(cats), len(ValidCategories))
	}
	for _, c := range cats {
		if !ValidCategories[c.Key] {
			t.Fatalf("category %q is not in ValidCategories", c.Key)
		}
		if !validCategoryTones[c.Tone] {
			t.Fatalf("category %q has tone %q, want a semantic BadgeTone", c.Key, c.Tone)
		}
		for _, lang := range []string{"en", "zh", "es", "pt", "ja"} {
			if c.Labels[lang] == "" {
				t.Fatalf("category %q has no %s label", c.Key, lang)
			}
		}
	}
}

func TestPluginCategoriesReturnsCopy(t *testing.T) {
	cats := PluginCategories()
	cats[0].Labels["en"] = "changed"
	if PluginCategories()[0].Labels["en"] == "changed" {
		t.Fatal("PluginCategories exposes a shared label map")
	}
}
