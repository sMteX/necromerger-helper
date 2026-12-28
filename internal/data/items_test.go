package data

import (
	"testing"
	"unicode/utf8"
)

func TestItemsAreDistinctAndFitACell(t *testing.T) {
	if len(ItemsByID) != len(Items) {
		t.Errorf("Expected unique IDs, got %d for %d items", len(ItemsByID), len(Items))
	}
	labels := make(map[string]bool)
	for _, item := range Items {
		if item.Label == "" || utf8.RuneCountInString(item.Label) > 5 {
			t.Errorf("%s: label %q does not fit a cell", item.Name, item.Label)
		}
		if labels[item.Label] {
			t.Errorf("%s: label %q is used twice", item.Name, item.Label)
		}
		labels[item.Label] = true
	}
}
