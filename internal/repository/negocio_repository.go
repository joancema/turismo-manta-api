// Package repository define el contrato de persistencia (Repository Pattern) y
// una implementación en memoria. La interfaz permite intercambiar la
// implementación concreta (memoria, GORM/SQLite, etc.) sin tocar el service ni
// el handler — y, sobre todo, permite MOCKEAR el repositorio en los tests.
package repository

import (
	"errors"
	"sort"
	"sync"

	"turismo-manta-api/internal/models"
)

// ErrNoEncontrado se retorna cuando no existe un negocio con el ID o nombre
// solicitado. Es un error de dominio (sentinel) que las capas superiores
// comparan con errors.Is.
var ErrNoEncontrado = errors.New("negocio no encontrado")

// NegocioRepository es el contrato que cualquier almacén de negocios debe
// cumplir. El service depende de ESTA interfaz, nunca de una implementación
// concreta: eso es lo que nos permite testear el service con un mock.
type NegocioRepository interface {
	Crear(n *models.Negocio) error
	ObtenerPorID(id int) (*models.Negocio, error)
	ObtenerPorNombre(nombre string) (*models.Negocio, error)
	Listar() ([]*models.Negocio, error)
	Actualizar(n *models.Negocio) error
	Eliminar(id int) error
}

// NegocioMemoria es la implementación en memoria del repositorio. Útil para
// desarrollo, demos y tests de integración sin base de datos real.
type NegocioMemoria struct {
	mu      sync.RWMutex
	datos   map[int]*models.Negocio
	proximo int
}

// NewNegocioMemoria construye un repositorio en memoria vacío.
func NewNegocioMemoria() *NegocioMemoria {
	return &NegocioMemoria{
		datos:   make(map[int]*models.Negocio),
		proximo: 1,
	}
}

// Aserción en tiempo de compilación: si NegocioMemoria deja de cumplir la
// interfaz, el programa NO compila. Es nuestra red de seguridad.
var _ NegocioRepository = (*NegocioMemoria)(nil)

func (r *NegocioMemoria) Crear(n *models.Negocio) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	n.ID = r.proximo
	r.proximo++
	copia := *n
	r.datos[n.ID] = &copia
	return nil
}

func (r *NegocioMemoria) ObtenerPorID(id int) (*models.Negocio, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.datos[id]
	if !ok {
		return nil, ErrNoEncontrado
	}
	copia := *n
	return &copia, nil
}

func (r *NegocioMemoria) ObtenerPorNombre(nombre string) (*models.Negocio, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, n := range r.datos {
		if n.Nombre == nombre {
			copia := *n
			return &copia, nil
		}
	}
	return nil, ErrNoEncontrado
}

func (r *NegocioMemoria) Listar() ([]*models.Negocio, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lista := make([]*models.Negocio, 0, len(r.datos))
	for _, n := range r.datos {
		copia := *n
		lista = append(lista, &copia)
	}
	// Orden estable por ID: evita tests intermitentes por el orden aleatorio
	// de iteración de los maps en Go.
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista, nil
}

func (r *NegocioMemoria) Actualizar(n *models.Negocio) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.datos[n.ID]; !ok {
		return ErrNoEncontrado
	}
	copia := *n
	r.datos[n.ID] = &copia
	return nil
}

func (r *NegocioMemoria) Eliminar(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.datos[id]; !ok {
		return ErrNoEncontrado
	}
	delete(r.datos, id)
	return nil
}
