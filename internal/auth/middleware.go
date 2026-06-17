package auth

import (
	"net/http"
	"strings"
)

// Autenticacion es el middleware que exige un JWT válido en el header
// Authorization: Bearer <token>. Sin token o con token inválido responde 401.
// Es la pieza que, en los tests, verificamos que devuelve 401 sin credenciales.
func Autenticacion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		encabezado := r.Header.Get("Authorization")
		partes := strings.SplitN(encabezado, " ", 2)
		if len(partes) != 2 || partes[0] != "Bearer" {
			http.Error(w, `{"error":"token requerido"}`, http.StatusUnauthorized)
			return
		}
		if _, err := ValidarToken(partes[1]); err != nil {
			http.Error(w, `{"error":"token inválido"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
