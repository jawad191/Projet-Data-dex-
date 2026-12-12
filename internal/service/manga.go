package service

import (
	"datadex-mangadex/internal/api"
	"strings"
)

func SearchManga(items []api.MangaItem, query string) []api.MangaItem {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return items
	}
	out := make([]api.MangaItem, 0, len(items))
	for _, m := range items {
		inTitle := strings.Contains(strings.ToLower(m.DisplayTitle()), q)
		inDesc := strings.Contains(strings.ToLower(m.DisplayDescription()), q)
		inAuthor := strings.Contains(strings.ToLower(m.AuthorName()), q)
		if inTitle || inDesc || inAuthor {
			out = append(out, m)
		}
	}
	return out
}

func FilterManga(items []api.MangaItem, status, demographic, rating string) []api.MangaItem {
	st := strings.ToLower(strings.TrimSpace(status))
	demo := strings.ToLower(strings.TrimSpace(demographic))
	rat := strings.ToLower(strings.TrimSpace(rating))

	out := make([]api.MangaItem, 0, len(items))
	for _, m := range items {
		if st != "" && strings.ToLower(m.Attributes.Status) != st {
			continue
		}
		if demo != "" && strings.ToLower(m.Attributes.PublicationDemographic) != demo {
			continue
		}
		if rat != "" && strings.ToLower(m.Attributes.ContentRating) != rat {
			continue
		}
		out = append(out, m)
	}
	return out
}

func PaginateManga(items []api.MangaItem, page, pageSize int) ([]api.MangaItem, int, int, []int) {
	if pageSize <= 0 {
		pageSize = 10
	}
	if len(items) == 0 {
		return []api.MangaItem{}, 1, 1, []int{1}
	}
	totalPages := (len(items) + pageSize - 1) / pageSize
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * pageSize
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	pages := make([]int, totalPages)
	for i := 0; i < totalPages; i++ {
		pages[i] = i + 1
	}
	return items[start:end], page, totalPages, pages
}