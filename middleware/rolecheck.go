// middleware/rolecheck.go
package middleware
import (
	"animecommunityproject/utils"
	"net/http"
	"strings"
)

// CheckRole ensures only allowed roles can access a route
// Usage: r.Handle("/admin", Middelware.Authenticate(Middelware.CheckRole("admin")(AdminHandler)))
func CheckRole(allowedRoles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value(RoleKey).(string)
			if !ok {
				utils.SendErr(w, http.StatusForbidden, "Role not found in context")
				return
			}

			for _, allowed := range allowedRoles {
				if strings.EqualFold(role, allowed) {
					// ✅ role is allowed → continue
					next(w, r)
					return
				}
			}

			// ❌ role not in allowedRoles
			utils.SendErr(w, http.StatusForbidden, "Access denied: insufficient permissions")
		}
	}
}
