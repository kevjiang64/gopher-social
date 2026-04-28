package store

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

type PaginatedFeedQuery struct {
	Limit  int      `json:"limit" validate:"gte=1,lte=10"`
	Offset int      `json:"offset" validate:"gte=0" `
	Sort   string   `json:"sort" validate:"oneof=asc desc"`
	Tags   []string `json:"tags" validate:"max=5"`
	Search string   `json:"search" validate:"max=100"`
	Since  string   `json:"since"`
	Until  string   `json:"until"`
}

func (p PaginatedFeedQuery) Parse(r *http.Request) (PaginatedFeedQuery, error) {

	qs := r.URL.Query()

	limit := qs.Get("limit")

	if limit != "" {
		l, err := strconv.Atoi(limit)
		if err != nil {
			return p, nil
		}

		p.Limit = l
	}

	sort := qs.Get("sort")
	if sort != "" {
		p.Sort = sort
	}

	tags := qs.Get("tags")
	if tags != "" {
		p.Tags = strings.Split(tags, ",")
	}

	search := qs.Get("search")
	if search != "" {
		p.Search = search
	}

	since := qs.Get("since")
	if since != "" {
		p.Since = parseTime(since)

	}

	until := qs.Get("until")
	if until != "" {
		p.Until = parseTime(until)

	}
	return p, nil
}

func parseTime(timeStr string) string {
	t, err := time.Parse(time.DateTime, timeStr)
	if err != nil {
		return ""
	}
	return t.Format(time.DateTime)
}
