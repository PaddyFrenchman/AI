package stage02

import (
	"errors"
	"sort"
)

type Item struct {
	ID, Text string
	Priority int
	Required bool
}

func Assemble(items []Item, budget int, count func(string) int) ([]Item, int, error) {
	if budget < 0 || count == nil {
		return nil, 0, errors.New("invalid budget or counter")
	}
	selected := []Item{}
	optional := []Item{}
	seen := map[string]bool{}
	used := 0
	for _, item := range items {
		if item.ID == "" || seen[item.ID] || count(item.Text) < 0 {
			return nil, 0, errors.New("invalid item")
		}
		seen[item.ID] = true
		if item.Required {
			selected = append(selected, item)
			used += count(item.Text)
		} else {
			optional = append(optional, item)
		}
	}
	if used > budget {
		return nil, 0, errors.New("required context exceeds budget")
	}
	sort.Slice(optional, func(i, j int) bool {
		if optional[i].Priority == optional[j].Priority {
			return optional[i].ID < optional[j].ID
		}
		return optional[i].Priority > optional[j].Priority
	})
	for _, item := range optional {
		size := count(item.Text)
		if size <= budget-used {
			selected = append(selected, item)
			used += size
		}
	}
	return selected, used, nil
}
