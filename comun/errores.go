// Package comun reúne lo que comparten todos los paquetes del sistema:
// los tipos de error propios, las validaciones de datos y el formato de fecha.
//
// Es un paquete "hoja": no importa a ningún otro paquete del proyecto. Por eso
// clientes, tecnicos, servicios, productos e inspecciones pueden importarlo
// sin crear dependencias circulares (que Go no permite).
package comun

import (
	"errors"
	"fmt"
)

// Errores base del sistema. Cada paquete los envuelve con %w al crear sus
// propios errores; así el menú puede preguntar con errors.Is(err, comun.ErrNoEncontrado)
// sin importar si el error vino de clientes, de servicios o de productos.
var (
	// ErrNoEncontrado indica que el ID buscado no corresponde a ningún registro.
	ErrNoEncontrado = errors.New("no encontrado")
	// ErrDuplicado indica que ya existe un registro con el mismo dato único
	// (RUC de un cliente, cédula de un técnico, registro sanitario de un producto).
	ErrDuplicado = errors.New("ya está registrado")
)

// ErrValidacion es un tipo de error propio: además del mensaje guarda qué campo
// falló. El menú lo recupera con errors.As para decirle al usuario exactamente
// qué dato debe corregir.
//
// Se usa un struct y no solo errors.New porque un texto no se puede consultar:
// con el struct, el código que recibe el error puede leer el campo Campo.
type ErrValidacion struct {
	Campo  string // nombre del dato que no pasó la validación, p. ej. "RUC"
	Motivo string // explicación para el usuario
}

// Error implementa la interfaz error de Go. Cualquier tipo que tenga este
// método ES un error: Go no exige declarar "implements".
func (e *ErrValidacion) Error() string {
	return fmt.Sprintf("dato no válido en %s: %s", e.Campo, e.Motivo)
}

// Validacion crea un ErrValidacion. Devuelve el tipo error (y no *ErrValidacion)
// para que quien lo reciba lo trate como cualquier otro error.
func Validacion(campo, motivo string) error {
	return &ErrValidacion{Campo: campo, Motivo: motivo}
}

// ErrEstado indica que se pidió una operación que no es posible en el estado
// actual del registro, por ejemplo finalizar un servicio que todavía no empieza.
type ErrEstado struct {
	Entidad string // "servicio", "inspección"...
	ID      int
	Actual  string // estado en que está
	Pedido  string // operación o estado que se pidió
}

func (e *ErrEstado) Error() string {
	return fmt.Sprintf("%s #%d está %q: no se puede %s", e.Entidad, e.ID, e.Actual, e.Pedido)
}

// NoEncontrado arma el error estándar de "registro no encontrado", envolviendo
// ErrNoEncontrado con %w para que errors.Is lo siga reconociendo.
func NoEncontrado(entidad string, id int) error {
	return fmt.Errorf("%s #%d %w", entidad, id, ErrNoEncontrado)
}

// Duplicado arma el error estándar de dato único repetido.
func Duplicado(entidad, campo, valor string, idExistente int) error {
	return fmt.Errorf("%s con %s %s %w (#%d)", entidad, campo, valor, ErrDuplicado, idExistente)
}
