// Estos tests usan SOLO el paquete `testing` estándar, sin testify, para mostrar
// que una librería de aserciones no es obligatoria: para casos simples, el
// stdlib alcanza. Verificamos con if + t.Errorf/t.Fatalf.
//
//	t.Fatalf -> reporta y CORTA el test (cuando seguir no tiene sentido)
//	t.Errorf -> reporta la falla pero el test continúa
package repository

import (
	"errors"
	"testing"

	"turismo-manta-api/internal/models"
)

func TestNegocioMemoria_CrearYObtener(t *testing.T) {
	// Preparar
	repo := NewNegocioMemoria()
	n := &models.Negocio{Nombre: "Hostal Manta", Tipo: "hotel"}

	// Ejecutar: crear y luego recuperar por el ID asignado.
	if err := repo.Crear(n); err != nil {
		t.Fatalf("Crear devolvió error: %v", err)
	}
	if n.ID == 0 {
		t.Fatal("esperaba un ID asignado distinto de cero")
	}
	obtenido, err := repo.ObtenerPorID(n.ID)

	// Verificar
	if err != nil {
		t.Fatalf("ObtenerPorID devolvió error: %v", err)
	}
	if obtenido.Nombre != "Hostal Manta" {
		t.Errorf("nombre = %q, esperaba %q", obtenido.Nombre, "Hostal Manta")
	}
}

func TestNegocioMemoria_ObtenerInexistente(t *testing.T) {
	// Preparar: repo vacío.
	repo := NewNegocioMemoria()

	// Ejecutar + Verificar: un ID inexistente debe dar ErrNoEncontrado.
	if _, err := repo.ObtenerPorID(42); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("err = %v, esperaba ErrNoEncontrado", err)
	}
}

func TestNegocioMemoria_ActualizarYEliminar(t *testing.T) {
	// Preparar: un negocio ya creado.
	repo := NewNegocioMemoria()
	n := &models.Negocio{Nombre: "Café del Puerto", Tipo: "cafetería"}
	_ = repo.Crear(n)

	// Ejecutar: actualizar el tipo.
	n.Tipo = "restaurante"
	if err := repo.Actualizar(n); err != nil {
		t.Fatalf("Actualizar: %v", err)
	}

	// Verificar el cambio.
	actualizado, _ := repo.ObtenerPorID(n.ID)
	if actualizado.Tipo != "restaurante" {
		t.Errorf("tipo = %q, esperaba %q", actualizado.Tipo, "restaurante")
	}

	// Ejecutar: eliminar; después debe responder ErrNoEncontrado.
	if err := repo.Eliminar(n.ID); err != nil {
		t.Fatalf("Eliminar: %v", err)
	}
	if _, err := repo.ObtenerPorID(n.ID); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("tras eliminar esperaba ErrNoEncontrado, obtuve %v", err)
	}
}

func TestNegocioMemoria_Listar(t *testing.T) {
	// Preparar: dos negocios.
	repo := NewNegocioMemoria()
	_ = repo.Crear(&models.Negocio{Nombre: "A", Tipo: "hotel"})
	_ = repo.Crear(&models.Negocio{Nombre: "B", Tipo: "hotel"})

	// Ejecutar
	lista, err := repo.Listar()

	// Verificar: dos elementos.
	if err != nil {
		t.Fatalf("Listar: %v", err)
	}
	if len(lista) != 2 {
		t.Errorf("len = %d, esperaba 2", len(lista))
	}
}
