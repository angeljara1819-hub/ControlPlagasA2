// Package clientes define la clase Cliente y el Registro que los guarda.
//
// Cambio frente al Aprendizaje Autónomo 1: antes cada dato vivía en su propio
// map global (nombres, rucs, telefonos...) y cualquier parte del paquete podía
// cambiarlo. Ahora un cliente es un struct con campos privados: solo se crea
// con NuevoCliente (que valida todo) y solo se modifica con sus setters (que
// vuelven a validar). Es la encapsulación de la Unidad 3.
package clientes

import (
	"fmt"
	"sort"
	"strings"

	"controlplagas/comun"
)

// Tipos de cliente que acepta el sistema.
const (
	Residencial = "residencial"
	Comercial   = "comercial"
	Industrial  = "industrial"
)

// tiposValidos es un array (tamaño fijo): los tipos de cliente no cambian
// mientras el programa corre.
var tiposValidos = [3]string{Residencial, Comercial, Industrial}

// Cliente es la clase que representa a un cliente de la empresa.
//
// Todos los campos empiezan con minúscula, así que son privados del paquete:
// desde main no se puede escribir c.ruc = "123". Para leerlos están los getters
// (ID, Nombre, RUC...) y para cambiarlos los setters (SetTelefono, SetDireccion).
type Cliente struct {
	id        int
	nombre    string
	ruc       string
	telefono  string
	direccion string
	tipo      string
}

// NuevoCliente es el constructor: valida todos los datos y solo devuelve un
// cliente si todos son correctos. El ID lo asigna el Registro al agregarlo.
func NuevoCliente(nombre, ruc, telefono, direccion, tipo string) (*Cliente, error) {
	c := &Cliente{}
	var err error
	if c.nombre, err = comun.Texto("nombre", nombre, 80); err != nil {
		return nil, err
	}
	if c.ruc, err = comun.RUC(ruc); err != nil {
		return nil, err
	}
	if c.tipo, err = comun.Opcion("tipo de cliente", tipo, tiposValidos[:]); err != nil {
		return nil, err
	}
	// Teléfono y dirección se validan con los mismos setters que se usan después
	// para modificarlos: una sola regla para crear y para actualizar.
	if err = c.SetTelefono(telefono); err != nil {
		return nil, err
	}
	if err = c.SetDireccion(direccion); err != nil {
		return nil, err
	}
	return c, nil
}

// ---------- Getters ----------
// Siguiendo la convención de Go (Effective Go), los getters no llevan el
// prefijo "Get": se llaman igual que el dato.

func (c *Cliente) ID() int           { return c.id }
func (c *Cliente) Nombre() string    { return c.nombre }
func (c *Cliente) RUC() string       { return c.ruc }
func (c *Cliente) Telefono() string  { return c.telefono }
func (c *Cliente) Direccion() string { return c.direccion }
func (c *Cliente) Tipo() string      { return c.tipo }

// ---------- Setters ----------
// No hay SetRUC ni SetTipo a propósito: el RUC identifica al cliente y no
// debe cambiar después de registrarlo.

// SetTelefono cambia el teléfono de contacto si tiene un formato válido.
// Si no es válido, el cliente se queda con el teléfono anterior.
func (c *Cliente) SetTelefono(telefono string) error {
	t, err := comun.Telefono(telefono)
	if err != nil {
		return err
	}
	c.telefono = t
	return nil
}

// SetDireccion cambia la dirección del cliente (obligatoria, hasta 120 caracteres).
func (c *Cliente) SetDireccion(direccion string) error {
	d, err := comun.Texto("dirección", direccion, 120)
	if err != nil {
		return err
	}
	c.direccion = d
	return nil
}

// String implementa la interfaz fmt.Stringer: fmt.Println(c) usa este método
// automáticamente para mostrar al cliente.
func (c *Cliente) String() string {
	return fmt.Sprintf("#%d %s | RUC %s | %s | tel. %s | %s",
		c.id, c.nombre, c.ruc, c.tipo, c.telefono, c.direccion)
}

// ---------- Registro de clientes ----------

// Registro guarda los clientes en memoria. Reemplaza a los maps globales del
// Autónomo 1: ahora el almacenamiento es un objeto que main crea y controla.
//
// Estructura de datos: un map indexado por ID, porque la operación más
// frecuente es buscar un cliente por su ID (acceso directo, sin recorrer).
type Registro struct {
	clientes    map[int]*Cliente
	siguienteID int
}

// NuevoRegistro crea un registro vacío. Los maps de Go deben crearse con make
// antes de usarse: escribir en un map nil provoca un panic.
func NuevoRegistro() *Registro {
	return &Registro{clientes: make(map[int]*Cliente), siguienteID: 1}
}

// Agregar asigna un ID al cliente y lo guarda. Rechaza un RUC ya registrado.
func (r *Registro) Agregar(c *Cliente) (int, error) {
	if c == nil {
		return 0, comun.Validacion("cliente", "no se puede agregar un cliente vacío")
	}
	for _, existente := range r.clientes {
		if existente.ruc == c.ruc {
			return 0, comun.Duplicado("cliente", "RUC", c.ruc, existente.id)
		}
	}
	c.id = r.siguienteID
	r.siguienteID++
	r.clientes[c.id] = c
	return c.id, nil
}

// Buscar devuelve el cliente con ese ID o un error que envuelve comun.ErrNoEncontrado.
func (r *Registro) Buscar(id int) (*Cliente, error) {
	c, ok := r.clientes[id]
	if !ok {
		return nil, comun.NoEncontrado("cliente", id)
	}
	return c, nil
}

// Existe indica si hay un cliente con ese ID.
func (r *Registro) Existe(id int) bool {
	_, ok := r.clientes[id]
	return ok
}

// Eliminar da de baja al cliente.
func (r *Registro) Eliminar(id int) error {
	if !r.Existe(id) {
		return comun.NoEncontrado("cliente", id)
	}
	delete(r.clientes, id)
	return nil
}

// Listar devuelve los clientes del tipo indicado ordenados por ID.
// Con tipo vacío o "todos" devuelve todos. Un tipo desconocido es un error,
// para que el usuario no confunda "no hay clientes" con "escribí mal el tipo".
func (r *Registro) Listar(tipo string) ([]*Cliente, error) {
	filtro := ""
	if t := strings.ToLower(strings.TrimSpace(tipo)); t != "" && t != "todos" {
		var err error
		if filtro, err = comun.Opcion("tipo de cliente", tipo, tiposValidos[:]); err != nil {
			return nil, err
		}
	}
	lista := make([]*Cliente, 0, len(r.clientes))
	for _, c := range r.clientes {
		if filtro == "" || c.tipo == filtro {
			lista = append(lista, c)
		}
	}
	// Recorrer un map en Go no garantiza orden: se ordena el slice por ID.
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista, nil
}
