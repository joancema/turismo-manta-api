// Package models define las entidades de dominio de la plataforma de turismo
// receptivo multi-idioma de Manta.
package models

// EstadoNegocio representa el ciclo de preparación de un negocio para atender
// turistas extranjeros. Es una máquina de estados finita: la transición a
// "preparado" NO es libre (ver la regla en el service).
type EstadoNegocio string

const (
	EstadoNoPreparado   EstadoNegocio = "no_preparado"
	EstadoEnPreparacion EstadoNegocio = "en_preparacion"
	EstadoPreparado     EstadoNegocio = "preparado"
)

// Negocio es un establecimiento local (restaurante, hotel, operador) que se
// suscribe a la plataforma para captar turistas según el idioma que atiende.
type Negocio struct {
	ID              int           `json:"id"`
	Nombre          string        `json:"nombre"`
	Tipo            string        `json:"tipo"`
	IdiomasAtencion []string      `json:"idiomas_atencion"`
	Estado          EstadoNegocio `json:"estado"`
	Lat             float64       `json:"lat"`
	Lng             float64       `json:"lng"`
}
