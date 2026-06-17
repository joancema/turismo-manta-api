// Package service contiene la lógica de negocio. Depende de la INTERFAZ del
// repositorio, nunca de una implementación concreta: por eso se puede testear
// de forma aislada con un mock.
package service

import (
	"errors"
	"strings"

	"turismo-manta-api/internal/models"
	"turismo-manta-api/internal/repository"
)

// Errores de dominio del service.
var (
	ErrDatosInvalidos     = errors.New("datos del negocio inválidos")
	ErrNombreDuplicado    = errors.New("ya existe un negocio con ese nombre")
	ErrTransicionInvalida = errors.New("transición de estado no permitida")
)

type NegocioService struct {
	repo repository.NegocioRepository
}

// NewNegocioService recibe la dependencia por constructor (inyección de
// dependencias): el service no sabe si el repo es memoria, GORM o un mock.
func NewNegocioService(repo repository.NegocioRepository) *NegocioService {
	return &NegocioService{repo: repo}
}

// Registrar valida y crea un negocio nuevo. Reglas: nombre y tipo obligatorios,
// y el nombre debe ser único. Todo negocio nace en estado "no_preparado".
func (s *NegocioService) Registrar(n *models.Negocio) error {
	if strings.TrimSpace(n.Nombre) == "" || strings.TrimSpace(n.Tipo) == "" {
		return ErrDatosInvalidos
	}
	_, err := s.repo.ObtenerPorNombre(n.Nombre)
	switch {
	case err == nil:
		return ErrNombreDuplicado
	case errors.Is(err, repository.ErrNoEncontrado):
		// Caso esperado: no existe, podemos crear.
	default:
		return err
	}
	n.Estado = models.EstadoNoPreparado
	return s.repo.Crear(n)
}

// MarcarPreparado intenta mover un negocio al estado "preparado". Regla de la
// máquina de estados: solo se permite si el negocio está "en_preparacion" Y
// tiene al menos un idioma de atención declarado. Esta regla NO se resuelve con
// CRUD puro — es justo el tipo de lógica que vale la pena testear.
func (s *NegocioService) MarcarPreparado(id int) error {
	n, err := s.repo.ObtenerPorID(id)
	if err != nil {
		return err
	}
	if n.Estado != models.EstadoEnPreparacion {
		return ErrTransicionInvalida
	}
	if len(n.IdiomasAtencion) == 0 {
		return ErrTransicionInvalida
	}
	n.Estado = models.EstadoPreparado
	return s.repo.Actualizar(n)
}

func (s *NegocioService) Obtener(id int) (*models.Negocio, error) {
	return s.repo.ObtenerPorID(id)
}

func (s *NegocioService) Listar() ([]*models.Negocio, error) {
	return s.repo.Listar()
}
