package middleware

import (
	"net/http"
	"strings"
	"todo-list-api/util"
)

func (m *Middlewares) AuthenticateJWT(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			util.SendError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		headerArr := strings.Split(header, " ")
		if len(headerArr) != 2 || headerArr[0] != "Bearer" {
			util.SendError(w, http.StatusUnauthorized, "Invalid authorization header format")
			return
		}

		tokenString := headerArr[1]
		claims, err := util.ValidateJWT(tokenString, m.cnf.JwtSecretKey)
		if err != nil {
			util.SendError(w, http.StatusUnauthorized, "Invalid or expired token")
			return
		}

		ctx := util.SetUserID(r.Context(), claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
