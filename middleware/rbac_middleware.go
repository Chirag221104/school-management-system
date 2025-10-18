package middleware

import (
	"net/http"

	"school-management-system/models"
	"school-management-system/utils"
)

// RequireRole checks if user has required role
func RequireRole(allowedRoles ...models.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get role from context
			role, ok := r.Context().Value(RoleKey).(models.Role)
			if !ok {
				utils.SendError(w, http.StatusForbidden, "Access denied: Unable to determine user role")
				return
			}

			// Check if user's role is allowed
			roleAllowed := false
			for _, allowedRole := range allowedRoles {
				if role == allowedRole {
					roleAllowed = true
					break
				}
			}

			if !roleAllowed {
				utils.SendError(w, http.StatusForbidden, "Access denied: Insufficient permissions for this operation")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// AdminOnly middleware allows only admin users
func AdminOnly(next http.Handler) http.Handler {
	return RequireRole(models.RoleAdmin)(next)
}

// StudentOrAdmin middleware allows students and admins
func StudentOrAdmin(next http.Handler) http.Handler {
	return RequireRole(models.RoleAdmin, models.RoleStudent)(next)
}
