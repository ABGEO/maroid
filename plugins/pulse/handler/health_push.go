package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/go-chi/render"
	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/problem"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

const (
	pathHealthValues = "/health/values"

	// pushBodyMax holds 1000 items of about 55 bytes, with room for a longer key.
	pushBodyMax = 256 << kibShift

	pushItemsMax = 1000
)

type pushItem struct {
	Metric string   `json:"metric"`
	Date   string   `json:"date"`
	Value  *float64 `json:"value"`
}

type pushRequest struct {
	Items []pushItem `json:"items"`
}

func (p *pushRequest) validate() []problem.FieldFailure {
	var failures fieldFailures

	if len(p.Items) < 1 || len(p.Items) > pushItemsMax {
		failures.add("items", fmt.Sprintf("must hold 1 to %d items", pushItemsMax))
	}

	return failures
}

// checkedItem is an item of a push after the checks that need no record.
type checkedItem struct {
	key      string
	date     time.Time
	value    float64
	failures fieldFailures
}

func (c *checkedItem) refused() bool {
	return len(c.failures) > 0
}

// checkItems runs the checks of each item that need no record: the date, the value,
// and a repeat. today is the date of the acting user.
func checkItems(items []pushItem, today string, zone *time.Location) []checkedItem {
	checked := make([]checkedItem, len(items))
	seen := map[string]int{}

	for index, item := range items {
		pointer := fmt.Sprintf("items/%d/", index)
		checked[index] = checkItem(item, pointer, today, zone)

		if item.Metric == "" || checked[index].date.IsZero() {
			continue
		}

		key := item.Metric + " " + item.Date
		if first, repeated := seen[key]; repeated {
			checked[index].failures.add(pointer+"date",
				fmt.Sprintf("repeats the metric and the date of item %d", first))
		} else {
			seen[key] = index
		}
	}

	return checked
}

// checkItem runs the checks of one item that need no record and no other item.
func checkItem(item pushItem, pointer string, today string, zone *time.Location) checkedItem {
	current := checkedItem{key: item.Metric}

	date, err := time.Parse(time.DateOnly, item.Date)

	switch {
	case err != nil:
		current.failures.add(pointer+"date", "must be a date, 2026-11-30")
	case date.Format(time.DateOnly) > today:
		current.failures.add(pointer+"date", "must be today or earlier in "+zone.String())
	default:
		current.date = date
	}

	if item.Value == nil {
		current.failures.add(pointer+"value", "must be a number")
	} else {
		current.value = *item.Value
	}

	return current
}

// pushRefusedError holds every failure of a push that pulse stores nothing of.
type pushRefusedError struct {
	failures []problem.FieldFailure
}

func (e *pushRefusedError) Error() string {
	return fmt.Sprintf("push: %d failures", len(e.failures))
}

// checkMetrics runs the checks of each item against the metrics of the person, and
// answers the items to store. An item that failed an earlier check is skipped.
func checkMetrics(checked []checkedItem, rows []model.HealthLink) []model.HealthItem {
	stored := make([]model.HealthItem, 0, len(checked))

	for index := range checked {
		current := &checked[index]
		if current.refused() {
			continue
		}

		pointer := fmt.Sprintf("items/%d/", index)
		found := slices.IndexFunc(rows, func(row model.HealthLink) bool {
			return row.Key == current.key
		})

		switch {
		case found < 0:
			current.failures.add(pointer+"metric", "names no metric of yours")
		case rows[found].Archived():
			current.failures.add(pointer+"metric", "names a metric whose question is archived")
		default:
			link := &rows[found]

			limits := link.Number()
			if current.value < limits.Min || current.value > limits.Max {
				current.failures.add(pointer+"value", fmt.Sprintf(
					"must be from %s to %s, the limits of the question",
					formatNumber(limits.Min), formatNumber(limits.Max)))

				continue
			}

			stored = append(stored, model.HealthItem{
				QuestionID: link.QuestionID,
				Date:       current.date,
				Value:      current.value,
			})
		}
	}

	return stored
}

func formatNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func collectFailures(checked []checkedItem) []problem.FieldFailure {
	var failures []problem.FieldFailure
	for _, item := range checked {
		failures = append(failures, item.failures...)
	}

	return failures
}

// Push handles POST /health/values. Pulse stores every item of the push or none, and
// an item of a date that holds a Health value replaces it.
func (h *HealthHandler) Push(w http.ResponseWriter, r *http.Request) {
	var req pushRequest
	if !readBodyOf(w, r, &req, pushBodyMax) {
		return
	}

	now := h.now()
	zone := pluginapi.ActingTimeZone(r.Context())
	checked := checkItems(req.Items, now.In(zone).Format(time.DateOnly), zone)

	err := inTx(
		r.Context(),
		h.db,
		"storing the push",
		func(ctx context.Context, tx *sqlx.Tx) error {
			metrics := repository.NewHealthMetric(tx)

			rows, txErr := metrics.ListByKeys(ctx, pushedKeys(checked))
			if txErr != nil {
				return fmt.Errorf("reading the metrics: %w", txErr)
			}

			stored := checkMetrics(checked, rows)
			if failures := collectFailures(checked); len(failures) > 0 {
				return &pushRefusedError{failures: failures}
			}

			if txErr = repository.NewValue(tx).StoreHealth(ctx, stored, now); txErr != nil {
				return fmt.Errorf("storing the values: %w", txErr)
			}

			return metrics.Received(ctx, pushedKeys(checked), now)
		},
	)

	var refusal *pushRefusedError

	switch {
	case errors.As(err, &refusal):
		problem.Write(w, r, problem.NewValidationFailed(refusal.failures...))
	case err != nil:
		failWrite(w, r, h.logger, "failed to store the push", err)
	default:
		render.Status(r, http.StatusOK)
		render.JSON(w, r, map[string]int{"stored": len(req.Items)})
	}
}

// pushedKeys answers each key of the push once.
func pushedKeys(checked []checkedItem) []string {
	keys := make([]string, 0, 1)
	for _, item := range checked {
		if !slices.Contains(keys, item.key) {
			keys = append(keys, item.key)
		}
	}

	return keys
}
