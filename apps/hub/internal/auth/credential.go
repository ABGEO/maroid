package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/httplog/v3"

	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/libs/rest/problem"
)

const (
	// AuthorizationHeader carries an API key.
	AuthorizationHeader = "Authorization"

	bearerScheme    = "Bearer"
	challengeHeader = "WWW-Authenticate"
	absentChallenge = `Bearer realm="maroid"`
	refusedKey      = `Bearer realm="maroid", error="invalid_token"`
)

// APIKeyResolver answers the grant of an active API key and the active user record
// that holds it.
type APIKeyResolver interface {
	ResolveAPIKey(ctx context.Context, raw string) (*model.APIKeyGrant, *model.User, error)
}

type apiKeyKey struct{}

// ContextWithAPIKey returns a context that carries the grant of the key that
// authenticated the request.
func ContextWithAPIKey(ctx context.Context, grant model.APIKeyGrant) context.Context {
	return context.WithValue(ctx, apiKeyKey{}, grant)
}

// APIKeyFromContext answers the grant of the key that authenticated the request, and
// false for a request of the session.
func APIKeyFromContext(ctx context.Context) (model.APIKeyGrant, bool) {
	grant, ok := ctx.Value(apiKeyKey{}).(model.APIKeyGrant)

	return grant, ok
}

// WriteAPIKeyRefusal answers access-denied with the challenge of a refused key. Every
// refusal of a key writes this same answer, so it tells nothing about a key that
// existed.
func WriteAPIKeyRefusal(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(challengeHeader, refusedKey)
	problem.Write(w, r, problem.NewAccessDenied())
}

// Credential returns a middleware that takes the session cookie or an API key, and
// resolves the acting user of the request. Only the routes of one workspace mount
// it. A key acts with no right of an administrator.
func Credential(
	logger *slog.Logger,
	verifier TokenVerifier,
	resolver IdentityResolver,
	keys APIKeyResolver,
) func(http.Handler) http.Handler {
	logger = logger.With(
		slog.String("component", "middleware"),
		slog.String("middleware", "credential"),
	)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := SessionCookie(r)
			header := r.Header.Get(AuthorizationHeader)

			switch {
			case header != "" && tokenString != "":
				writeTwoCredentials(w, r)
			case header != "":
				serveKey(w, r, next, logger, resolver, keys, header)
			default:
				claims, user, err := resolve(r.Context(), logger, verifier, resolver, tokenString)
				if err != nil {
					w.Header().Set(challengeHeader, absentChallenge)
					sendAccessDeniedResponse(w, r)

					return
				}

				next.ServeHTTP(
					w,
					r.WithContext(withSession(r.Context(), resolver, tokenString, claims, user)),
				)
			}
		})
	}
}

func serveKey(
	w http.ResponseWriter,
	r *http.Request,
	next http.Handler,
	logger *slog.Logger,
	resolver IdentityResolver,
	keys APIKeyResolver,
	header string,
) {
	ctx := r.Context()

	scheme, value, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, bearerScheme) {
		logger.InfoContext(
			ctx,
			"an api key was refused",
			slog.String("reason", "the scheme is not bearer"),
		)
		WriteAPIKeyRefusal(w, r)

		return
	}

	grant, user, err := keys.ResolveAPIKey(ctx, value)
	if err != nil {
		refuseKey(w, r, logger, grant, err)

		return
	}

	httplog.SetAttrs(ctx, slog.String("api_key_id", grant.ID))

	ctx = context.WithValue(ctx, userIDKey, user.ID)
	ctx = WithActingUser(ctx, resolver, user)
	ctx = ContextWithAdministrator(ctx, false)
	ctx = ContextWithAPIKey(ctx, *grant)

	next.ServeHTTP(w, r.WithContext(ctx))
}

// refuseKey answers a key that failed. A failure of the database is no refusal of
// the key, so it answers internal.
func refuseKey(
	w http.ResponseWriter,
	r *http.Request,
	logger *slog.Logger,
	grant *model.APIKeyGrant,
	err error,
) {
	ctx := r.Context()

	var reason string

	switch {
	case errors.Is(err, errs.ErrAPIKeyNotFound):
		reason = "no active key holds the value"
	case errors.Is(err, errs.ErrUserNotFound):
		reason = "the user record of the key is not active"
	default:
		logger.ErrorContext(ctx, "resolving an api key failed", slog.Any("error", err))
		problem.Write(w, r, problem.NewInternal())

		return
	}

	attributes := []any{slog.String("reason", reason)}
	if grant != nil {
		attributes = append(attributes, slog.String("api_key_id", grant.ID))
	}

	logger.InfoContext(ctx, "an api key was refused", attributes...)
	WriteAPIKeyRefusal(w, r)
}
