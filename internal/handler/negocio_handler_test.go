// Tests del handler con httptest: levantamos el router real (con middleware de
// auth y repositorio en memoria) y hacemos requests sin abrir un puerto. Es un
// test de integración liviano: ejercita handler + service + repo juntos.
package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"turismo-manta-api/internal/auth"
	"turismo-manta-api/internal/handler"
	"turismo-manta-api/internal/models"
	"turismo-manta-api/internal/repository"
	"turismo-manta-api/internal/service"
)

// construirRouter arma el router igual que main, pero con repo en memoria.
// Lo reusamos en cada test para partir siempre de un estado limpio.
func construirRouter() http.Handler {
	repo := repository.NewNegocioMemoria()
	svc := service.NewNegocioService(repo)
	h := handler.NewNegocioHandler(svc)

	r := chi.NewRouter()
	r.Route("/api/v1/negocios", func(r chi.Router) {
		r.Use(auth.Autenticacion)
		h.Rutas(r)
	})
	return r
}

// tokenValido genera un JWT real para los requests autenticados.
func tokenValido(t *testing.T) string {
	t.Helper()
	tok, err := auth.GenerarToken(1)
	require.NoError(t, err)
	return tok
}

func TestCrearNegocio_Exitoso(t *testing.T) {
	// Preparar: router limpio + cuerpo JSON + token válido en el header.
	router := construirRouter()
	cuerpo, _ := json.Marshal(models.Negocio{Nombre: "Marisquería El Faro", Tipo: "restaurante"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/negocios/", bytes.NewReader(cuerpo))
	req.Header.Set("Authorization", "Bearer "+tokenValido(t))
	rec := httptest.NewRecorder() // graba la respuesta en memoria

	// Ejecutar: el router procesa el request como si viniera de la red.
	router.ServeHTTP(rec, req)

	// Verificar: 201 Created y el negocio nace en no_preparado con ID asignado.
	require.Equal(t, http.StatusCreated, rec.Code)
	var creado models.Negocio
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&creado))
	assert.Equal(t, models.EstadoNoPreparado, creado.Estado)
	assert.NotZero(t, creado.ID)
}

func TestObtenerNegocio_NoEncontrado(t *testing.T) {
	// Preparar: pedimos un ID que no existe.
	router := construirRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/negocios/999", nil)
	req.Header.Set("Authorization", "Bearer "+tokenValido(t))
	rec := httptest.NewRecorder()

	// Ejecutar
	router.ServeHTTP(rec, req)

	// Verificar: 404 Not Found.
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

// Caso clave de seguridad: sin token la ruta protegida responde 401.
func TestRutaProtegida_SinToken(t *testing.T) {
	// Preparar: request SIN header Authorization.
	router := construirRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/negocios/", nil)
	rec := httptest.NewRecorder()

	// Ejecutar
	router.ServeHTTP(rec, req)

	// Verificar: el middleware corta con 401 antes de llegar al handler.
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestListarNegocios_Vacio(t *testing.T) {
	// Preparar: router limpio, sin negocios cargados.
	router := construirRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/negocios/", nil)
	req.Header.Set("Authorization", "Bearer "+tokenValido(t))
	rec := httptest.NewRecorder()

	// Ejecutar
	router.ServeHTTP(rec, req)

	// Verificar: 200 OK y una lista vacía.
	require.Equal(t, http.StatusOK, rec.Code)
	var lista []models.Negocio
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&lista))
	assert.Empty(t, lista)
}

func TestCrearNegocio_JSONInvalido(t *testing.T) {
	// Preparar: cuerpo que NO es JSON válido.
	router := construirRouter()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/negocios/", bytes.NewReader([]byte("{no-es-json")))
	req.Header.Set("Authorization", "Bearer "+tokenValido(t))
	rec := httptest.NewRecorder()

	// Ejecutar
	router.ServeHTTP(rec, req)

	// Verificar: 400 Bad Request.
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
