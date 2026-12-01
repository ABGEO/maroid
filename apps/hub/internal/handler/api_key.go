package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/abgeo/maroid/apps/hub/internal/apikey"
	"github.com/abgeo/maroid/apps/hub/internal/auth"
	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/libs/rest/page"
	"github.com/abgeo/maroid/libs/rest/problem"
)

const (
	apiKeyIDParam   = "apiKeyId"
	fieldRequired   = "the field is required"
	notADate        = "the value is not a date"
	expiresOnMember = "/expires_on"
)

// APIKey is the handler of the routes under /auth/api-keys. The session alone reaches
// them, so a key never creates or revokes a key.
type APIKey struct {
	logger   *slog.Logger
	verifier auth.TokenVerifier
	resolver auth.IdentityResolver
	service  *apikey.Service
}

var _ Handler = (*APIKey)(nil)

// NewAPIKey creates a new APIKey handler.
func NewAPIKey(
	logger *slog.Logger,
	verifier auth.TokenVerifier,
	resolver auth.IdentityResolver,
	service *apikey.Service,
) *APIKey {
	return &APIKey{
		logger: logger.With(
			slog.String("component", "handler"),
			slog.String("handler", "api-key"),
		),
		verifier: verifier,
		resolver: resolver,
		service:  service,
	}
}

// Register registers the routes under /auth/api-keys. The create mounts no
// idempotency middleware, because its store would keep the value.
func (h *APIKey) Register(router chi.Router) {
	h.logger.Debug("registering routes")

	router.Route("/auth/api-keys", func(r chi.Router) {
		r.Use(auth.Middleware(h.logger, h.verifier, h.resolver))

		r.Get("/", Wrap(h.logger, h.List))
		r.Post("/", Wrap(h.logger, h.Create))
		r.Delete("/{"+apiKeyIDParam+"}", Wrap(h.logger, h.Revoke))
	})
}

type apiKeyInput struct {
	Name        *string      `json:"name"`
	WorkspaceID *string      `json:"workspace_id"`
	ExpiresOn   optionalDate `json:"expires_on"`
}

// optionalDate tells a member that the body leaves out from a member that is null.
type optionalDate struct {
	present bool
	raw     json.RawMessage
}

func (d *optionalDate) UnmarshalJSON(data []byte) error {
	d.present = true
	d.raw = bytes.Clone(data)

	return nil
}

// date answers the date, nil for null, or the failure of the member.
func (d optionalDate) date() (*time.Time, *problem.FieldFailure) {
	if !d.present {
		return nil, &problem.FieldFailure{Detail: fieldRequired, Pointer: expiresOnMember}
	}

	var text *string
	if err := json.Unmarshal(d.raw, &text); err != nil {
		return nil, &problem.FieldFailure{Detail: notADate, Pointer: expiresOnMember}
	}

	if text == nil {
		return nil, nil
	}

	parsed, err := time.Parse(time.DateOnly, *text)
	if err != nil {
		return nil, &problem.FieldFailure{Detail: notADate, Pointer: expiresOnMember}
	}

	return &parsed, nil
}

type apiKeyBody struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	WorkspaceID string     `json:"workspace_id"`
	LastFour    string     `json:"last_four"`
	State       string     `json:"state"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresOn   *string    `json:"expires_on"`
	LastUsedAt  *time.Time `json:"last_used_at"`
}

type createdAPIKeyBody struct {
	apiKeyBody

	Value string `json:"value"`
}

func toAPIKeyBody(key *model.APIKey) apiKeyBody {
	body := apiKeyBody{
		ID:          key.ID,
		Name:        key.Name,
		WorkspaceID: key.WorkspaceID,
		LastFour:    key.LastFour,
		State:       string(key.State),
		CreatedAt:   key.CreatedAt.UTC(),
	}

	if key.ExpiresOn != nil {
		date := key.ExpiresOn.Format(time.DateOnly)
		body.ExpiresOn = &date
	}

	if key.LastUsedAt != nil {
		used := key.LastUsedAt.UTC()
		body.LastUsedAt = &used
	}

	return body
}

// List answers one page of the keys of the acting user.
func (h *APIKey) List(w http.ResponseWriter, r *http.Request) error {
	asked, failure := page.ReadRequest(r, page.Options{})
	if failure != nil {
		problem.Write(w, r, failure)

		return nil
	}

	window, err := h.service.List(r.Context(), asked)
	if err != nil {
		problem.Write(w, r, problem.NewInternal())

		return fmt.Errorf("listing the api keys: %w", err)
	}

	bodies := make([]apiKeyBody, 0, len(window.Items))
	for index := range window.Items {
		bodies = append(bodies, toAPIKeyBody(&window.Items[index]))
	}

	answered, err := page.New(r, bodies, window.Next, window.Prev)
	if err != nil {
		problem.Write(w, r, problem.NewInternal())

		return fmt.Errorf("building the page: %w", err)
	}

	render.JSON(w, r, answered)

	return nil
}

// Create writes a key for one workspace of the acting user, and answers its value once.
func (h *APIKey) Create(w http.ResponseWriter, r *http.Request) error {
	var input apiKeyInput

	if failure := decodeObject(r, &input); failure != nil {
		problem.Write(w, r, failure)

		return nil
	}

	expiresOn, failure := input.check()
	if failure != nil {
		problem.Write(w, r, problem.NewValidationFailed(*failure))

		return nil
	}

	created, err := h.service.Create(r.Context(), model.APIKeyInput{
		Name:        *input.Name,
		WorkspaceID: *input.WorkspaceID,
		ExpiresOn:   expiresOn,
	})
	if err != nil {
		return h.fail(w, r, err, "creating an api key")
	}

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, createdAPIKeyBody{
		apiKeyBody: toAPIKeyBody(&created.Key),
		Value:      created.Value.Text(),
	})

	return nil
}

// check answers the expiry, or the failure of the first member that the body lacks
// or that holds no date.
func (input apiKeyInput) check() (*time.Time, *problem.FieldFailure) {
	if input.Name == nil {
		return nil, &problem.FieldFailure{Detail: fieldRequired, Pointer: "/name"}
	}

	if input.WorkspaceID == nil {
		return nil, &problem.FieldFailure{Detail: fieldRequired, Pointer: "/workspace_id"}
	}

	return input.ExpiresOn.date()
}

// Revoke deletes one key of the acting user.
func (h *APIKey) Revoke(w http.ResponseWriter, r *http.Request) error {
	if err := h.service.Revoke(r.Context(), chi.URLParam(r, apiKeyIDParam)); err != nil {
		return h.fail(w, r, err, "revoking an api key")
	}

	w.WriteHeader(http.StatusNoContent)

	return nil
}

func (h *APIKey) fail(w http.ResponseWriter, r *http.Request, err error, doing string) error {
	var field *apikey.FieldError

	switch {
	case errors.As(err, &field):
		problem.Write(w, r, problem.NewValidationFailed(problem.FieldFailure{
			Detail: field.Reason, Pointer: "/" + field.Field,
		}))
	case errors.Is(err, errs.ErrMemberNotFound):
		problem.Write(w, r, problem.NewNotFound())
	case errors.Is(err, errs.ErrAPIKeyNotFound):
		problem.Write(w, r, problem.NewNotFound().
			WithDetail("The acting user holds no API key with this identifier."))
	default:
		problem.Write(w, r, problem.NewInternal())

		return fmt.Errorf("%s: %w", doing, err)
	}

	return nil
}
