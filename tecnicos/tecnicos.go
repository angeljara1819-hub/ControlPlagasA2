// Package tecnicos define la clase Tecnico (el personal que ejecuta los
// servicios) y el Registro que los guarda.
package tecnicos

import (
	"fmt"
	"sort"

	"controlplagas/comun"
)

// Especialidades que puede tener un técnico. "general" puede atender
// cualquier tipo de servicio; las demás coinciden con los códigos de los
// tipos de servicio del paquete servicios.
const (
	Rastreros = "rastreros"
	Voladores = "voladores"
	Roedores  = "roedores"
	General   = "general"
)

var especialidadesValidas = [4]string{Rastreros, Voladores, Roedores, General}

// Tecnico es la clase que representa a un técnico de campo.
// Sus campos son privados: el estado activo/inactivo solo cambia con
// Activar y Desactivar, nunca asignando el campo desde fuera.
type Tecnico struct {
	id           int
	nombre       string
	cedula       string
	especialidad string
	activo       bool
}

// NuevoTecnico valida los datos y crea un técnico activo.
// La cédula se valida con el dígito verificador (ver comun.Cedula).
func NuevoTecnico(nombre, cedula, especialidad string) (*Tecnico, error) {
	t := &Tecnico{activo: true}
	var err error
	if t.nombre, err = comun.Texto("nombre", nombre, 80); err != nil {
		return nil, err
	}
	if t.cedula, err = comun.Cedula(cedula); err != nil {
		return nil, err
	}
	if err = t.SetEspecialidad(especialidad); err != nil {
		return nil, err
	}
	return t, nil
}

// Getters.
func (t *Tecnico) ID() int              { return t.id }
func (t *Tecnico) Nombre() string       { return t.nombre }
func (t *Tecnico) Cedula() string       { return t.cedula }
func (t *Tecnico) Especialidad() string { return t.especialidad }
func (t *Tecnico) EstaActivo() bool     { return t.activo }

// SetEspecialidad cambia la especialidad si es una de las permitidas.
func (t *Tecnico) SetEspecialidad(especialidad string) error {
	e, err := comun.Opcion("especialidad", especialidad, especialidadesValidas[:])
	if err != nil {
		return err
	}
	t.especialidad = e
	return nil
}

// Activar vuelve a habilitar al técnico para recibir servicios.
func (t *Tecnico) Activar() { t.activo = true }

// Desactivar lo deja sin servicios nuevos (vacaciones, permiso, salida).
func (t *Tecnico) Desactivar() { t.activo = false }

// PuedeAtender indica si el técnico puede ejecutar un tipo de servicio:
// debe estar activo y ser de esa especialidad o de especialidad general.
// Devuelve un error que explica el motivo cuando no puede.
func (t *Tecnico) PuedeAtender(codigoServicio string) error {
	if !t.activo {
		return &comun.ErrEstado{Entidad: "técnico", ID: t.id, Actual: "inactivo", Pedido: "asignarle servicios"}
	}
	if t.especialidad != General && t.especialidad != codigoServicio {
		return comun.Validacion("técnico", fmt.Sprintf(
			"%s es especialista en %s y el servicio es de %s", t.nombre, t.especialidad, codigoServicio))
	}
	return nil
}

// String implementa fmt.Stringer.
func (t *Tecnico) String() string {
	estado := "activo"
	if !t.activo {
		estado = "inactivo"
	}
	return fmt.Sprintf("#%d %s | CI %s | %s | %s", t.id, t.nombre, t.cedula, t.especialidad, estado)
}

// ---------- Registro de técnicos ----------

// Registro guarda los técnicos en un map indexado por ID.
type Registro struct {
	tecnicos    map[int]*Tecnico
	siguienteID int
}

// NuevoRegistro crea un registro vacío.
func NuevoRegistro() *Registro {
	return &Registro{tecnicos: make(map[int]*Tecnico), siguienteID: 1}
}

// Agregar asigna un ID al técnico y lo guarda. Rechaza cédulas repetidas.
func (r *Registro) Agregar(t *Tecnico) (int, error) {
	if t == nil {
		return 0, comun.Validacion("técnico", "no se puede agregar un técnico vacío")
	}
	for _, existente := range r.tecnicos {
		if existente.cedula == t.cedula {
			return 0, comun.Duplicado("técnico", "cédula", t.cedula, existente.id)
		}
	}
	t.id = r.siguienteID
	r.siguienteID++
	r.tecnicos[t.id] = t
	return t.id, nil
}

// Buscar devuelve el técnico con ese ID.
func (r *Registro) Buscar(id int) (*Tecnico, error) {
	t, ok := r.tecnicos[id]
	if !ok {
		return nil, comun.NoEncontrado("técnico", id)
	}
	return t, nil
}

// ListarActivos devuelve los técnicos activos ordenados por ID.
func (r *Registro) ListarActivos() []*Tecnico {
	return r.listar(func(t *Tecnico) bool { return t.activo })
}

// ListarTodos devuelve todos los técnicos, activos e inactivos.
func (r *Registro) ListarTodos() []*Tecnico {
	return r.listar(func(*Tecnico) bool { return true })
}

// listar recorre el map, se queda con los técnicos que cumplen la condición
// y los ordena por ID. La condición se recibe como función para no repetir
// el mismo recorrido en ListarActivos y ListarTodos.
func (r *Registro) listar(incluir func(*Tecnico) bool) []*Tecnico {
	lista := make([]*Tecnico, 0, len(r.tecnicos))
	for _, t := range r.tecnicos {
		if incluir(t) {
			lista = append(lista, t)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}
