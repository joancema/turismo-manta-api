package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"turismo-manta-api/internal/models"
	"turismo-manta-api/internal/repository"
)

// repoMock es un doble de prueba del NegocioRepository hecho con testify/mock.
// Nos deja testear el SERVICE de forma aislada, sin base de datos: controlamos
// exactamente qué devuelve cada método del repo.
//
// Todos los métodos siguen el mismo patrón de testify/mock:
//
//	m.Called(args...) -> registra la llamada y trae lo que configuramos con .On()
//	args.Error(0)     -> devuelve como error el valor en la posición 0
//	args.Get(0)       -> devuelve el valor en la posición 0 como interface{} (hay que castear)
type repoMock struct {
	mock.Mock
}

func (m *repoMock) Crear(n *models.Negocio) error {
	return m.Called(n).Error(0)
}

func (m *repoMock) ObtenerPorID(id int) (*models.Negocio, error) {
	args := m.Called(id)
	n, _ := args.Get(0).(*models.Negocio) // casteo seguro: si es nil, n queda nil
	return n, args.Error(1)
}

func (m *repoMock) ObtenerPorNombre(nombre string) (*models.Negocio, error) {
	args := m.Called(nombre)
	n, _ := args.Get(0).(*models.Negocio)
	return n, args.Error(1)
}

func (m *repoMock) Listar() ([]*models.Negocio, error) {
	args := m.Called()
	l, _ := args.Get(0).([]*models.Negocio)
	return l, args.Error(1)
}

func (m *repoMock) Actualizar(n *models.Negocio) error {
	return m.Called(n).Error(0)
}

func (m *repoMock) Eliminar(id int) error {
	return m.Called(id).Error(0)
}

// El mock también debe cumplir el contrato: aserción en compilación.
var _ repository.NegocioRepository = (*repoMock)(nil)

// Test table-driven de la regla de máquina de estados: es el corazón de la
// lógica de negocio, y por eso es lo que más vale la pena testear. Un solo test
// recorre todos los casos definidos en la tabla `casos`.
func TestMarcarPreparado(t *testing.T) {
	casos := []struct {
		nombre    string
		negocio   *models.Negocio
		esperaErr error
	}{
		{
			nombre:    "transición válida: en_preparacion + idiomas declarados",
			negocio:   &models.Negocio{ID: 1, Estado: models.EstadoEnPreparacion, IdiomasAtencion: []string{"en", "fr"}},
			esperaErr: nil,
		},
		{
			nombre:    "rechaza si el negocio está no_preparado",
			negocio:   &models.Negocio{ID: 2, Estado: models.EstadoNoPreparado, IdiomasAtencion: []string{"en"}},
			esperaErr: ErrTransicionInvalida,
		},
		{
			nombre:    "rechaza si no tiene idiomas declarados",
			negocio:   &models.Negocio{ID: 3, Estado: models.EstadoEnPreparacion, IdiomasAtencion: nil},
			esperaErr: ErrTransicionInvalida,
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			// Preparar: el mock devuelve el negocio del caso cuando se pida por ID.
			repo := new(repoMock)
			repo.On("ObtenerPorID", c.negocio.ID).Return(c.negocio, nil)
			// Solo en el caso válido esperamos que el service llame a Actualizar.
			if c.esperaErr == nil {
				repo.On("Actualizar", mock.AnythingOfType("*models.Negocio")).Return(nil)
			}
			svc := NewNegocioService(repo)

			// Ejecutar
			err := svc.MarcarPreparado(c.negocio.ID)

			// Verificar
			if c.esperaErr == nil {
				require.NoError(t, err)
				assert.Equal(t, models.EstadoPreparado, c.negocio.Estado)
				repo.AssertCalled(t, "Actualizar", mock.AnythingOfType("*models.Negocio"))
			} else {
				assert.ErrorIs(t, err, c.esperaErr)
				repo.AssertNotCalled(t, "Actualizar", mock.Anything)
			}
		})
	}
}

func TestRegistrar_RechazaNombreDuplicado(t *testing.T) {
	// Preparar: el mock simula que YA existe un negocio con ese nombre.
	// .On(método, args).Return(...) define qué devuelve el repo al ser llamado.
	repo := new(repoMock)
	existente := &models.Negocio{ID: 1, Nombre: "Marisquería El Faro"}
	repo.On("ObtenerPorNombre", "Marisquería El Faro").Return(existente, nil)
	svc := NewNegocioService(repo)

	// Ejecutar: intentamos registrar otro negocio con el mismo nombre.
	err := svc.Registrar(&models.Negocio{Nombre: "Marisquería El Faro", Tipo: "restaurante"})

	// Verificar: debe rechazar con ErrNombreDuplicado y NUNCA llamar a Crear.
	require.ErrorIs(t, err, ErrNombreDuplicado)
	repo.AssertNotCalled(t, "Crear", mock.Anything)
}

func TestRegistrar_Exitoso(t *testing.T) {
	// Preparar: el mock dice que NO existe (ErrNoEncontrado) y acepta el Crear.
	repo := new(repoMock)
	repo.On("ObtenerPorNombre", "Cafetería Pacífico").Return(nil, repository.ErrNoEncontrado)
	repo.On("Crear", mock.AnythingOfType("*models.Negocio")).Return(nil)
	svc := NewNegocioService(repo)

	// Ejecutar
	n := &models.Negocio{Nombre: "Cafetería Pacífico", Tipo: "cafetería"}
	err := svc.Registrar(n)

	// Verificar: sin error y el negocio nace en estado no_preparado.
	require.NoError(t, err)
	assert.Equal(t, models.EstadoNoPreparado, n.Estado)
}

func TestRegistrar_RechazaDatosVacios(t *testing.T) {
	// Preparar: con datos inválidos no debería ni consultar el repo.
	repo := new(repoMock)
	svc := NewNegocioService(repo)

	// Ejecutar: nombre en blanco y tipo vacío.
	err := svc.Registrar(&models.Negocio{Nombre: "  ", Tipo: ""})

	// Verificar: falla en la validación, antes de tocar el repo.
	require.ErrorIs(t, err, ErrDatosInvalidos)
	repo.AssertNotCalled(t, "ObtenerPorNombre", mock.Anything)
}
