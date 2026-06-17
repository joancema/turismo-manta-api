// Comando api: punto de entrada de la plataforma de turismo multi-idioma de
// Manta. Cablea las capas (repository -> service -> handler) e inicia el
// servidor HTTP.
package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"turismo-manta-api/internal/auth"
	"turismo-manta-api/internal/handler"
	"turismo-manta-api/internal/repository"
	"turismo-manta-api/internal/service"
)

func main() {
	// Inyección de dependencias manual: la implementación concreta (memoria) se
	// elige AQUÍ; el resto del sistema solo conoce la interfaz NegocioRepository.
	repo := repository.NewNegocioMemoria()
	svc := service.NewNegocioService(repo)
	negocioHandler := handler.NewNegocioHandler(svc)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Endpoint público de login (demo): entrega un JWT para el usuario 1.
	r.Post("/auth/login", func(w http.ResponseWriter, _ *http.Request) {
		tok, err := auth.GenerarToken(1)
		if err != nil {
			http.Error(w, "error generando token", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"` + tok + `"}`))
	})

	// Rutas protegidas por JWT.
	r.Route("/api/v1/negocios", func(r chi.Router) {
		r.Use(auth.Autenticacion)
		negocioHandler.Rutas(r)
	})

	log.Println("API turismo Manta escuchando en :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
