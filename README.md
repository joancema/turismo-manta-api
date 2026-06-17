# API Turismo Manta — Repositorio de referencia

Proyecto de referencia para **Aplicaciones Web II (TDI-601)**. Modela el backend
de una **plataforma de turismo receptivo multi-idioma en Manta**: negocios
locales que se suscriben para captar turistas de crucero según el idioma que
atienden.

> Este repo es **material de lectura y demostración**. La idea NO es copiar y
> pegar, sino entender cada patrón y aplicarlo a tu propio módulo del proyecto.

---

## El repo crece por etapas (tags de Git)

La solución es acumulativa. Cada semana agrega una **capa transversal** sobre el
mismo código. Puedes viajar entre etapas con `git checkout <tag>` y comparar con
`git diff`:

| Tag          | Semana | Qué agrega                                      |
|--------------|--------|-------------------------------------------------|
| `s10-jwt`    | S10    | Arquitectura en capas + autenticación JWT       |
| `s11-tests`  | S11    | **Capa de tests** (este entregable)             |
| `s12-...`    | S12    | (arquitectura avanzada — próximamente)          |

Para ver exactamente qué aportó el testing:

```bash
git diff s10-jwt s11-tests
```

Notarás algo importante: **el código de la aplicación casi no cambió.** Testear
no es reescribir; es escribir código *nuevo* (`_test.go`) que ejercita el que ya
tenías. Si para testear hubieras tenido que reescribir tu app, la arquitectura
estaría mal.

---

## Arquitectura en capas

```
cmd/api/main.go            → cablea las dependencias e inicia el servidor
internal/
  models/                  → entidades de dominio (Negocio + su máquina de estados)
  repository/              → contrato de persistencia (interfaz) + impl en memoria
  service/                 → reglas de negocio (lo que más vale la pena testear)
  handler/                 → API HTTP con Chi (traduce HTTP <-> service)
  auth/                    → JWT (infraestructura compartida del grupo)
```

La dirección de las dependencias siempre apunta hacia adentro:
`handler → service → repository (interfaz)`. El `service` **no sabe** si detrás
hay un mapa en memoria, GORM o un mock. Esa indiferencia es justo lo que hace
que el código sea testeable.

> **Nota sobre persistencia:** este repo usa el repositorio **en memoria** como
> implementación por defecto. Es deliberado: testear es independiente de la base
> de datos. Tu adaptador GORM/SQLite de S8 cumple la misma interfaz
> `NegocioRepository` y se enchufa sin tocar el resto.

---

## Cómo correr

```bash
# 1) Resolver dependencias (IMPORTANTE: primero esto)
go mod tidy

# 2) Compilar y validar
go build ./...
go vet ./...

# 3) Correr los tests con cobertura
go test ./... -cover

# 4) Levantar el servidor
go run ./cmd/api
#   POST http://localhost:8080/auth/login        → devuelve un JWT
#   GET  http://localhost:8080/api/v1/negocios    → requiere header Authorization: Bearer <token>
```

---

## La capa de testing (S11)

El repo muestra **tres estilos de test**, cada uno apropiado para una capa
distinta. Esa es la lección central de la semana: no todo se testea igual.

### 1. Service con mock — `internal/service/negocio_service_test.go`
Prueba la **lógica de negocio aislada**, sin base de datos. El repositorio se
reemplaza por un *mock* de `testify/mock` que controlamos: decidimos qué
devuelve cada método. Incluye un **test table-driven** de la máquina de estados
(`MarcarPreparado`), que es el patrón idiomático en Go para cubrir varios casos
con una sola función.

### 2. Handler con httptest — `internal/handler/negocio_handler_test.go`
Prueba la **API HTTP de punta a punta** (handler + service + repo en memoria)
usando `net/http/httptest`, sin abrir un puerto real. Verifica status codes,
cuerpos JSON y el caso de seguridad clave: **sin token, la ruta protegida
responde 401**.

### 3. Repositorio con `testing` puro — `internal/repository/negocio_repository_test.go`
Prueba la implementación en memoria usando **solo el paquete `testing`
estándar**, sin testify. Demuestra que para casos simples no necesitas una
librería de aserciones.

### Cobertura
La suite alcanza **~70%** de cobertura total. No es 100% a propósito: quedan
huecos (parte del handler, métodos del repo) que son **exactamente lo que te
toca completar en tu propio módulo** durante el taller.

```bash
go test ./... -coverpkg=./... -coverprofile=cover.out
go tool cover -func=cover.out   # cobertura por función
go tool cover -html=cover.out   # reporte visual en el navegador
```

---

## Stack

Go 1.22 · Chi v5 · golang-jwt v5 · testify (assert/require/mock)
