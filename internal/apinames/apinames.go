// Package apinames holds the names APIs give paging, sort and search
// parameters and fields, so gen (reading a spec) and add http (reading a
// response) recognise the same ones.
package apinames

var (
	// Page are page-number parameters.
	Page = []string{"page", "page_number", "pageNumber", "p"}
	// Size are page-size parameters.
	Size = []string{"per_page", "page_size", "pageSize", "limit", "size", "count", "top", "$top"}
	// Offset are offset parameters.
	Offset = []string{"offset", "skip", "start", "_start", "$skip"}
	// Total are fields holding the size of the whole set.
	Total = []string{"total", "count", "total_count", "totalCount", "total_results", "numFound"}
	// Sort are sort parameters.
	Sort = []string{"order_by", "ordering", "sort", "sort_by", "orderBy", "sortBy"}
	// Search are search parameters.
	Search = []string{"q", "query", "search", "filter", "term"}
	// Next are fields holding the next page's URL.
	Next = []string{"next", "next_url", "nextLink", "next_link"}
	// CursorOut are fields holding the next page's cursor.
	CursorOut = []string{"next_cursor", "nextCursor", "next_page_token", "nextPageToken", "cursor"}
	// CursorIn are parameters a cursor is sent back in.
	CursorIn = []string{"cursor", "page_token", "pageToken", "after"}
)
