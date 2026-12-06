package page

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/abgeo/maroid/libs/rest/problem"
)

const (
	defaultLimit = 20
	maxLimit     = 100

	limitParameter = "limit"
	sortParameter  = "sort"
)

// Options declares what one route takes. A route fills it once, and the
// reader refuses every parameter that the route does not declare.
type Options struct {
	// Bounded marks a collection that the deployment bounds, which answers every
	// item in one page and takes no limit and no cursor.
	Bounded bool
	// SortFields names the fields that sort takes. A route that names none
	// sorts by the identifier, and refuses every field that a request names.
	SortFields []string
	// Filters names the query parameters that narrow the collection. A cursor
	// carries their values, so a request that changes one retires it.
	Filters []string
	// Key checks the identifier that a cursor carries. A nil Key takes a UUID.
	Key Key
}

// Request holds what one request asks of a collection.
type Request struct {
	// Limit is the count of items to answer. It is zero for a bounded route.
	Limit int
	// Cursor names the position to read from, or nil for the first page.
	Cursor *Cursor
	// Sort holds the fields that the request named, each one optionally
	// prefixed with a sign.
	Sort []string
	// Filters holds the value of each declared filter that the request carries.
	Filters map[string]string
}

// ReadRequest reads limit, cursor and sort from the query and checks each
// one against what the route declares. It answers a failure that the caller
// writes, and a nil failure means the request is good.
func ReadRequest(r *http.Request, declared Options) (Request, *problem.Problem) {
	query := r.URL.Query()
	asked := Request{
		Filters: readFilters(r, declared),
	}

	if declared.Bounded {
		for _, name := range []string{limitParameter, cursorParameter} {
			if query.Has(name) {
				return Request{}, refuse(name, "this collection answers every item in one page")
			}
		}
	} else {
		limit, failure := readLimit(query.Get(limitParameter))
		if failure != nil {
			return Request{}, failure
		}

		asked.Limit = limit
	}

	sort, failure := readSort(query.Get(sortParameter), declared)
	if failure != nil {
		return Request{}, failure
	}

	asked.Sort = sort

	if raw := query.Get(cursorParameter); raw != "" {
		key := declared.Key
		if key == nil {
			key = UUIDKey
		}

		cursor, err := decodeCursor(raw, key)
		if err != nil {
			return Request{}, refuse(
				cursorParameter, "the value is not a cursor that this API produced",
			)
		}

		if !cursor.Matches(asked.Sort, asked.Filters) {
			return Request{}, problem.NewCursorStale()
		}

		asked.Cursor = &cursor
	}

	return asked, nil
}

// readLimit answers the default when the request names none, and refuses a
// value below 1 or above maxLimit.
func readLimit(raw string) (int, *problem.Problem) {
	if raw == "" {
		return defaultLimit, nil
	}

	outside := refuse(limitParameter, "the value is outside 1 to "+strconv.Itoa(maxLimit))
	limit, err := strconv.ParseUint(raw, 10, 32)

	switch {
	case errors.Is(err, strconv.ErrRange):
		return 0, outside
	case err != nil:
		return 0, refuse(limitParameter, "the value is not a number")
	case limit < 1 || limit > maxLimit:
		return 0, outside
	}

	return int(limit), nil
}

// readSort refuses every field that the route does not declare, and the detail
// names that field so a client learns the set from the failure.
func readSort(raw string, declared Options) ([]string, *problem.Problem) {
	if raw == "" {
		return nil, nil
	}

	fields := strings.Split(raw, ",")
	for _, field := range fields {
		bare := strings.TrimLeft(strings.TrimSpace(field), "+-")
		if !slices.Contains(declared.SortFields, bare) {
			return nil, refuse(sortParameter, "this route does not sort by "+bare)
		}
	}

	return fields, nil
}

// readFilters keeps the declared filters that the request carries, so that a
// cursor and a request compare on the same set.
func readFilters(r *http.Request, declared Options) map[string]string {
	query := r.URL.Query()
	filters := map[string]string{}

	for _, name := range declared.Filters {
		if value := query.Get(name); value != "" {
			filters[name] = value
		}
	}

	return filters
}

// refuse builds the failure of one parameter, naming it so a client learns
// which value to correct.
func refuse(parameter string, reason string) *problem.Problem {
	return problem.NewRequestInvalid().
		WithDetail("The " + parameter + " parameter is not valid: " + reason + ".")
}
