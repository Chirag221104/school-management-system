package middleware

import (
	"net/http"

	"school-management-system/models"
	"school-management-system/utils"
)

// AdminOnly middleware - only allows Admin role
func AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		roleValue := r.Context().Value("role")
		
		if roleValue == nil {
			utils.SendError(w, http.StatusForbidden, "No role in context")
			return
		}

		role, ok := roleValue.(string)
		if !ok {
			utils.SendError(w, http.StatusForbidden, "Invalid role type")
			return
		}

		if role != string(models.RoleAdmin) {
			utils.SendError(w, http.StatusForbidden, "Admin access required")
			return
		}

		next.ServeHTTP(w, r)
	})
}
