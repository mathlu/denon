package vtuner

import (
	"fmt"
	"net/url"
	"testing"
)

func TestPaged(t *testing.T) {
	list := []Item{Display("title"), Previous("http://x/")}
	for i := 1; i <= 25; i++ {
		list = append(list, Dir(fmt.Sprint(i), "http://x/", 1))
	}
	for _, tc := range []struct {
		query       string
		first, last string
		rows, total int
	}{
		{"startitems=1&enditems=10", "1", "10", 10, 25},
		{"startitems=15&enditems=25", "15", "25", 11, 25},
		{"startItems=21&endItems=30", "21", "25", 5, 25},
		{"start=11&howmany=5", "11", "15", 5, 25},
		{"startitems=26&enditems=35", "", "", 0, 25},
		{"startitems=0&enditems=3", "1", "3", 3, 25},
		{"startitems=9&enditems=2", "", "", 0, 25},
		{"startitems=-9223372036854775808&howmany=9223372036854775807", "1", "25", 25, 25},
	} {
		q, _ := url.ParseQuery(tc.query)
		p := NewPage(list...).Paged(q)
		if p.ItemCount != tc.total || len(p.Items) != tc.rows {
			t.Errorf("%s: count=%d rows=%d", tc.query, p.ItemCount, len(p.Items))
			continue
		}
		if tc.rows > 0 && (p.Items[0].Title != tc.first || p.Items[tc.rows-1].Title != tc.last) {
			t.Errorf("%s: %s..%s", tc.query, p.Items[0].Title, p.Items[tc.rows-1].Title)
		}
	}

	if p := NewPage(list...).Paged(url.Values{}); len(p.Items) != 27 {
		t.Errorf("unpaged request changed: %d rows", len(p.Items))
	}
	q := url.Values{"startitems": {"1"}, "enditems": {"10"}}
	if p := NewPage(Display("error")).Paged(q); len(p.Items) != 1 || p.ItemCount != 1 {
		t.Errorf("display-only page lost its text")
	}
}
