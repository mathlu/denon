package vtuner

import (
	"net/url"
	"strconv"
)

// Paged returns only the rows a receiver asked for. Receivers request a small
// window (startitems=1&enditems=10, 1-based and inclusive, or start/howmany)
// and older ones crash when sent the whole list. ItemCount stays the full
// total so they know how far they can scroll.
//
// Display and Previous rows are left out of paged lists: receivers have their
// own title and back button, and the extra rows shift the window. Pages with
// nothing else, such as errors, keep them. Without paging parameters the page
// is returned unchanged.
func (p *Page) Paged(q url.Values) *Page {
	start, ok := intParam(q, "startitems", "startItems", "start")
	if !ok {
		return p
	}
	rows := make([]Item, 0, len(p.Items))
	for _, it := range p.Items {
		if it.ItemType != "Display" && it.ItemType != "Previous" {
			rows = append(rows, it)
		}
	}
	if len(rows) == 0 {
		rows = p.Items
	}
	total := len(rows)
	start = min(max(start, 1), total+1) // also keeps the sums below from overflowing

	end, ok := intParam(q, "enditems", "endItems")
	if !ok {
		end = total
		if n, ok := intParam(q, "howmany"); ok && n < total {
			end = start - 1 + n
		}
	}
	from := start - 1
	to := min(max(end, from), total)
	return &Page{ItemCount: total, NoDataCache: p.NoDataCache, Items: rows[from:to]}
}

func intParam(q url.Values, names ...string) (int, bool) {
	for _, name := range names {
		if n, err := strconv.Atoi(q.Get(name)); err == nil {
			return n, true
		}
	}
	return 0, false
}
