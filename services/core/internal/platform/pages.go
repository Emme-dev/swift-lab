package platform

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
	"uuid"
)

const (
	usualPage   = 25
	largestPage = 100
	maxSearch   = 200
)

// ListQuery is the filters and the page that a caller asks for.
type ListQuery struct {
	Limit int
	// After holds the sort values of the last item on the previous page.
	After   []string
	values  url.Values
	filters string
}

// ReadList reads the query of a list. It refuses every parameter that is not named, and a cursor that
// belongs to other filters or does not have the given number of sort values.
func ReadList(r *http.Request, sortValues int, names ...string) (ListQuery, error) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return ListQuery{}, Unreadable("The address cannot be read.")
	}
	query := ListQuery{Limit: usualPage, values: values}
	for name, given := range values {
		if name != "limit" && name != "cursor" && !slices.Contains(names, name) {
			return ListQuery{}, Unreadable("The list has no filter with this name.")
		}
		if slices.ContainsFunc(given, func(value string) bool { return !isPlain(value) }) {
			return ListQuery{}, Unreadable("A filter has a character that is not allowed.")
		}
	}
	if values.Has("limit") {
		query.Limit, err = strconv.Atoi(values.Get("limit"))
		if err != nil || query.Limit < 1 || query.Limit > largestPage || len(values["limit"]) > 1 {
			return ListQuery{}, Unreadable("The limit must be 1 to 100.")
		}
	}

	filters := url.Values{}
	for _, name := range names {
		if values.Has(name) {
			filters[name] = values[name]
		}
	}
	sum := sha256.Sum256([]byte(r.URL.Path + "?" + filters.Encode()))
	query.filters = base64.RawURLEncoding.EncodeToString(sum[:8])
	if values.Has("cursor") {
		if query.After, err = query.readCursor(sortValues); err != nil {
			return ListQuery{}, err
		}
	}
	return query, nil
}

func isPlain(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsFunc(value, unicode.IsControl)
}

func (q ListQuery) readCursor(sortValues int) ([]string, error) {
	wrong := Unreadable("The cursor does not belong to this list.")
	raw, err := base64.RawURLEncoding.DecodeString(q.values.Get("cursor"))
	if err != nil || len(q.values["cursor"]) > 1 {
		return nil, wrong
	}
	var parts []string
	if json.Unmarshal(raw, &parts) != nil || len(parts) != sortValues+1 || parts[0] != q.filters {
		return nil, wrong
	}
	if slices.ContainsFunc(parts, func(part string) bool { return !isPlain(part) }) {
		return nil, wrong
	}
	return parts[1:], nil
}

// Next returns the cursor for the page after an item with these sort values.
func (q ListQuery) Next(sortValues ...string) (*string, error) {
	raw, err := json.Marshal(append([]string{q.filters}, sortValues...))
	if err != nil {
		return nil, err
	}
	cursor := base64.RawURLEncoding.EncodeToString(raw)
	return &cursor, nil
}

// AfterID returns a sort value that is an ID.
func (q ListQuery) AfterID(position int) (string, error) {
	if _, err := uuid.Parse(q.After[position]); err != nil {
		return "", Unreadable("The cursor does not belong to this list.")
	}
	return q.After[position], nil
}

// Search returns the text to look for, or nil.
func (q ListQuery) Search(name string) (*string, error) {
	given := q.values[name]
	if len(given) == 0 {
		return nil, nil
	}
	text := strings.TrimSpace(given[0])
	if length := utf8.RuneCountInString(text); len(given) > 1 || length < 1 || length > maxSearch {
		return nil, Unreadable("Search for 1 to 200 characters.")
	}
	return &text, nil
}

// OneOf returns the values of a filter, or nil when it is not used.
func (q ListQuery) OneOf(name string, allowed ...string) ([]string, error) {
	for _, value := range q.values[name] {
		if !slices.Contains(allowed, value) {
			return nil, Unreadable("A filter has a value that does not exist.")
		}
	}
	return q.values[name], nil
}

// IDs returns the values of a filter by ID, or nil when it is not used.
func (q ListQuery) IDs(name string) ([]string, error) {
	for _, value := range q.values[name] {
		if CheckID(name, value) != nil {
			return nil, Unreadable("A filter needs an ID.")
		}
	}
	return q.values[name], nil
}

// Page is the answer of every list.
type Page[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"nextCursor,omitempty"`
}

// NewPage builds an answer from one item more than the limit, which shows that there is a next page.
func NewPage[From, To any](query ListQuery, found []From, show func(From) To, sortValues func(From) []string) (Page[To], error) {
	page := Page[To]{Items: []To{}}
	if len(found) > query.Limit {
		found = found[:query.Limit]
		next, err := query.Next(sortValues(found[len(found)-1])...)
		if err != nil {
			return page, err
		}
		page.NextCursor = next
	}
	for _, one := range found {
		page.Items = append(page.Items, show(one))
	}
	return page, nil
}
