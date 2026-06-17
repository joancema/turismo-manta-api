// Package auth contiene la infraestructura compartida de autenticación (JWT).
// En el proyecto del semestre, auth es responsabilidad GRUPAL: un solo módulo
// que protege los endpoints de todos los integrantes.
package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// claveSecreta es la clave de firma. En producción vendría de una variable de
// entorno (lo veremos en S12); aquí la dejamos fija solo con fines didácticos.
var claveSecreta = []byte("turismo-manta-secreto-demo")

// Claims son los datos que viajan firmados dentro del token.
type Claims struct {
	UsuarioID int `json:"usuario_id"`
	jwt.RegisteredClaims
}

// GenerarToken emite un JWT firmado para un usuario, válido por 2 horas.
func GenerarToken(usuarioID int) (string, error) {
	claims := Claims{
		UsuarioID: usuarioID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(claveSecreta)
}

// ValidarToken parsea y verifica la firma de un token, devolviendo sus claims.
func ValidarToken(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(_ *jwt.Token) (any, error) {
		return claveSecreta, nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}
