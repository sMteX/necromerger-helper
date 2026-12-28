package board

import (
	"slices"
	"strconv"
	"strings"

	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
)

// picker is the type-to-filter list of items.
type picker struct {
	area   area
	query  string
	cursor int
}

// normalize makes "Grave 5", "grave5" and "GRAVE 5" equal.
func normalize(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "")
}

// matches returns the items fitting the query, best first.
func (p *picker) matches() []models.Item {
	query := normalize(p.query)
	// "gr5" also reads as something starting with "gr" at level 5
	letters := strings.TrimRight(query, "0123456789")
	level, _ := strconv.Atoi(query[len(letters):])
	// lower is better, negative means no match
	rank := func(item models.Item) int {
		label, name := normalize(item.Label), normalize(item.Name)
		switch {
		case query == "" || label == query:
			return 0
		case strings.HasPrefix(label, query) || strings.HasPrefix(name, query):
			return 1
		case level > 0 && item.Level == level && letters != "" &&
			(strings.HasPrefix(label, letters) || strings.HasPrefix(name, letters)):
			return 1
		case strings.Contains(name, query):
			return 2
		}
		return -1
	}

	var items []models.Item
	for _, item := range data.Items {
		if allowedIn(p.area, item) && rank(item) >= 0 {
			items = append(items, item)
		}
	}
	slices.SortStableFunc(items, func(a, b models.Item) int { return rank(a) - rank(b) })
	return items
}
