// Package admin_middleware protects the endpoints of the admin webapp (/admin/*, US #332, Taiga #333).
package admin_middleware

import (
	"context"
	"errors"
	"log"
	"net/http"

	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/handlers/response"
	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/services/admin_service"
)

// Authorizer returns the moderator identified by a user ID, or an admin_service error.
type Authorizer interface {
	Authorize(ctx context.Context, userID string) (admin_model.Admin, error)
}

type contextKey struct{}

var adminContextKey = contextKey{}

// TODO(DP-055): role, status codes and designation of the moderators.
// NewRequireAdmin only lets through the requests of moderators: users with the role Users.IsAdmin and an Active
// account. It runs after the auth middleware, which already verified the Firebase token. Without identity it answers
// 401 and without the role or with an account that is not Active, 403. The moderator is stored in the request context.
func NewRequireAdmin(resolver requester.Resolver, authorizer Authorizer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := requester.ID(w, r, resolver)
			if !ok {
				return
			}
			admin, err := authorizer.Authorize(r.Context(), userID)
			if err != nil {
				writeAuthorizeError(w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(ContextWithAdmin(r.Context(), admin)))
		})
	}
}

// ContextWithAdmin returns a copy of ctx that carries the moderator. Handler tests use it to simulate a request that
// already went through RequireAdmin.
func ContextWithAdmin(ctx context.Context, admin admin_model.Admin) context.Context {
	return context.WithValue(ctx, adminContextKey, admin)
}

// AdminFromContext returns the moderator authorized by RequireAdmin.
func AdminFromContext(ctx context.Context) (admin_model.Admin, bool) {
	admin, ok := ctx.Value(adminContextKey).(admin_model.Admin)
	return admin, ok
}

func writeAuthorizeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, admin_service.ErrNotAdmin):
		response.WriteError(w, http.StatusForbidden, "admin role required")
	case errors.Is(err, admin_service.ErrAccountNotActive):
		response.WriteError(w, http.StatusForbidden, "account is not active")
	case errors.Is(err, admin_service.ErrUserNotFound):
		response.WriteError(w, http.StatusUnauthorized, "user not registered")
	case errors.Is(err, admin_service.ErrInvalidUserID):
		response.WriteError(w, http.StatusBadRequest, "invalid user id")
	default:
		log.Printf("authorize admin: %v", err)
		response.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
