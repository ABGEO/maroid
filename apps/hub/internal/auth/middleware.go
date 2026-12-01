package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/libs/rest/problem"
)

var (
	errMissingToken          = errors.New("auth: the request carries no token")
	errMissingFederatedClaim = errors.New("auth: the token carries no federated claims")
)

type contextKey string

const (
	tokenContextKey  contextKey = "token"
	claimsKey        contextKey = "claims"
	userIDKey        contextKey = "user_id"
	administratorKey contextKey = "administrator"
)

// AdministrationPermission names what a route of an administrator needs, in the
// answer that refuses a person who is no administrator.
const AdministrationPermission = "administration"

// Middleware returns a HTTP middleware that verifies a access token and resolves
// the acting user of the request. It takes the session cookie alone, so a request
// with an Authorization header answers request-invalid beside a cookie and
// access-denied without one.
func Middleware(
	logger *slog.Logger,
	verifier TokenVerifier,
	resolver IdentityResolver,
) func(http.Handler) http.Handler {
	logger = logger.With(
		slog.String("component", "middleware"),
		slog.String("middleware", "auth"),
	)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := SessionCookie(r)

			if r.Header.Get(AuthorizationHeader) != "" {
				refuseHeader(w, r, logger, tokenString != "")

				return
			}

			claims, user, err := resolve(r.Context(), logger, verifier, resolver, tokenString)
			if err != nil {
				sendAccessDeniedResponse(w, r)

				return
			}

			ctx := withSession(r.Context(), resolver, tokenString, claims, user)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// refuseHeader answers a request that carries an Authorization header to a route
// that takes the session cookie alone.
func refuseHeader(w http.ResponseWriter, r *http.Request, logger *slog.Logger, withCookie bool) {
	if withCookie {
		writeTwoCredentials(w, r)

		return
	}

	logger.InfoContext(r.Context(), "a route of the session refused an authorization header")
	sendAccessDeniedResponse(w, r)
}

func writeTwoCredentials(w http.ResponseWriter, r *http.Request) {
	problem.Write(w, r, problem.NewRequestInvalid().WithDetail("One credential per request."))
}

// withSession puts the session and its user into the context.
func withSession(
	ctx context.Context,
	resolver IdentityResolver,
	tokenString string,
	claims *Claims,
	user *model.User,
) context.Context {
	ctx = context.WithValue(ctx, tokenContextKey, tokenString)
	ctx = context.WithValue(ctx, userIDKey, user.ID)
	ctx = context.WithValue(ctx, claimsKey, claims)
	ctx = WithActingUser(ctx, resolver, user)

	return ContextWithAdministrator(ctx, user.IsAdministrator)
}

// resolve reads the acting user of the request, and reports why it refused.
func resolve(
	ctx context.Context,
	logger *slog.Logger,
	verifier TokenVerifier,
	resolver IdentityResolver,
	tokenString string,
) (*Claims, *model.User, error) {
	if tokenString == "" {
		logger.WarnContext(ctx, "missing auth token")

		return nil, nil, errMissingToken
	}

	claims, err := verifier.Verify(ctx, tokenString)
	if err != nil {
		logger.ErrorContext(ctx, "invalid token", slog.Any("error", err))

		return nil, nil, fmt.Errorf("verifying the token: %w", err)
	}

	if claims.Federated.ConnectorID == "" || claims.Federated.UserID == "" {
		logger.ErrorContext(
			ctx,
			"the token carries no federated claims",
			slog.String("subject", claims.Subject),
		)

		return nil, nil, errMissingFederatedClaim
	}

	user, err := resolver.ResolveByProvider(
		ctx,
		claims.Federated.ConnectorID,
		claims.Federated.UserID,
	)
	if err != nil {
		logger.InfoContext(
			ctx,
			"no active user record holds the external account",
			slog.String("provider", claims.Federated.ConnectorID),
			slog.Any("error", err),
		)

		return nil, nil, fmt.Errorf("resolving the identity: %w", err)
	}

	return claims, user, nil
}

func sendAccessDeniedResponse(w http.ResponseWriter, r *http.Request) {
	problem.Write(w, r, problem.NewAccessDenied())
}

// TokenFromContext retrieves the access token from the context.
func TokenFromContext(ctx context.Context) string {
	token, _ := ctx.Value(tokenContextKey).(string)

	return token
}

// ClaimsFromContext retrieves the claims of the token from the context.
func ClaimsFromContext(ctx context.Context) *Claims {
	claims, _ := ctx.Value(claimsKey).(*Claims)

	return claims
}

// UserIDFromContext retrieves the Maroid user identifier from the context.
func UserIDFromContext(ctx context.Context) string {
	userID, _ := ctx.Value(userIDKey).(string)

	return userID
}

// ContextWithAdministrator returns a context that carries whether the acting user is
// an administrator.
func ContextWithAdministrator(ctx context.Context, administrator bool) context.Context {
	return context.WithValue(ctx, administratorKey, administrator)
}

// IsAdministratorFromContext reports whether the acting user is an administrator.
func IsAdministratorFromContext(ctx context.Context) bool {
	administrator, _ := ctx.Value(administratorKey).(bool)

	return administrator
}

// RequireAdministrator answers permission-denied, with the permission administration,
// to a person who is no administrator. It runs behind Middleware, which puts the mark
// into the context.
func RequireAdministrator(logger *slog.Logger) func(http.Handler) http.Handler {
	logger = logger.With(
		slog.String("component", "middleware"),
		slog.String("middleware", "administrator"),
	)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !IsAdministratorFromContext(r.Context()) {
				logger.InfoContext(r.Context(), "a route of an administrator refused a person")
				problem.Write(w, r, problem.NewPermissionDenied(AdministrationPermission, ""))

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
