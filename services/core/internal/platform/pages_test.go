package platform

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func readList(address string) (ListQuery, error) {
	return ReadList(httptest.NewRequest(http.MethodGet, address, nil), 2, "q", "status")
}

func TestACursorBelongsToOneListAndItsFilters(t *testing.T) {
	query, err := readList("/users?status=active&limit=2")
	if err != nil {
		t.Fatal(err)
	}
	page, err := NewPage(query, []int{1, 2, 3}, strconv.Itoa, func(i int) []string { return []string{strconv.Itoa(i), "x"} })
	if err != nil || len(page.Items) != 2 || page.NextCursor == nil {
		t.Fatalf("page = %+v, %v", page, err)
	}
	cursor := "&cursor=" + *page.NextCursor
	if next, err := readList("/users?status=active&limit=50" + cursor); err != nil || next.After[0] != "2" {
		t.Errorf("next page: %+v, %v", next, err)
	}
	for _, address := range []string{
		"/users?status=invited" + cursor, "/users?q=a&status=active" + cursor, "/other?status=active" + cursor,
		"/users?status=active&cursor=nonsense", "/users?status=active&cursor=", "/users?status=active" + cursor + cursor,
	} {
		if _, err := readList(address); err == nil {
			t.Errorf("%s was accepted", address)
		}
	}
	if last, err := NewPage(query, []int{1, 2}, strconv.Itoa, nil); err != nil || last.NextCursor != nil {
		t.Errorf("last page = %+v, %v", last, err)
	}
}

func TestWrongFiltersAreNeverIgnored(t *testing.T) {
	for _, address := range []string{
		"/users?state=active", "/users?limit=0", "/users?limit=101", "/users?limit=x", "/users?limit=1&limit=2",
		"/users?q=%00", "/users?q=%ff", "/users?q=%zz", "/users?a;b",
	} {
		if _, err := readList(address); err == nil {
			t.Errorf("%s was accepted", address)
		}
	}
	query, err := readList("/users?q=a&q=b&status=active&status=wrong")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := query.Search("q"); err == nil {
		t.Error("two searches were accepted")
	}
	if _, err := query.OneOf("status", "active"); err == nil {
		t.Error("a wrong status was accepted")
	}
	if _, err := query.IDs("status"); err == nil {
		t.Error("a wrong ID was accepted")
	}
}
