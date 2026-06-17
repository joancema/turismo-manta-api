// Package handler expone la API HTTP usando Chi. Traduce requests/responses
// HTTP hacia/desde el service, y mapea errores de dominio a status codes.
package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"turismo-manta-api/internal/models"
	"turismo-manta-api/internal/repository"
	"turismo-manta-api/internal/service"
)

type NegocioHandler struct {
	svc *service.NegocioService
}

func NewNegocioHandler(svc *service.NegocioService) *NegocioHandler {
	return &NegocioHandler{svc: svc}
}

// Rutas registra los endpoints de negocios en un router Chi.
func (h *NegocioHandler) Rutas(r chi.Router) {
	r.Get("/", h.listar)
	r.Post("/", h.crear)
	r.Get("/{id}", h.obtener)
}

func (h *NegocioHandler) listar(w http.ResponseWriter, _ *http.Request) {
	negocios, err := h.svc.Listar()
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error al listar")
		return
	}
	responderJSON(w, http.StatusOK, negocios)
}

func (h *NegocioHandler) crear(w http.ResponseWriter, r *http.Request) {
	var n models.Negocio
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		responderError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if err := h.svc.Registrar(&n); err != nil {
		switch {
		case errors.Is(err, service.ErrDatosInvalidos):
			responderError(w, http.StatusBadRequest, "datos inválidos")
		case errors.Is(err, service.ErrNombreDuplicado):
			responderError(w, http.StatusConflict, "nombre duplicado")
		default:
			responderError(w, http.StatusInternalServerError, "error interno")
		}
		return
	}
	responderJSON(w, http.StatusCreated, n)
}

func (h *NegocioHandler) obtener(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		responderError(w, http.StatusBadRequest, "id inválido")
		return
	}
	n, err := h.svc.Obtener(id)
	if err != nil {
		if errors.Is(err, repository.ErrNoEncontrado) {
			responderError(w, http.StatusNotFound, "no encontrado")
			return
		}
		responderError(w, http.StatusInternalServerError, "error interno")
		return
	}
	responderJSON(w, http.StatusOK, n)
}

func responderJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func responderError(w http.ResponseWriter, status int, msg string) {
	responderJSON(w, status, map[string]string{"error": msg})
}
