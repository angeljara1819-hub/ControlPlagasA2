package servicios

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"controlplagas/comun"
)

// Estados posibles de una orden de servicio.
const (
	Programado = "programado"
	EnCurso    = "en curso"
	Finalizado = "finalizado"
	Cancelado  = "cancelado"
)

// transiciones es la máquina de estados de una orden: para cada estado, la
// lista de estados a los que se puede pasar.
//
//	programado ──► en curso ──► finalizado
//	     │
//	     └──────► cancelado
//
// Finalizado y cancelado no tienen salidas: son estados finales. Tener las
// reglas en un map (y no en muchos if) permite cambiarlas en un solo lugar.
var transiciones = map[string][]string{
	Programado: {EnCurso, Cancelado},
	EnCurso:    {Finalizado},
}

// OrdenServicio es la clase que representa un servicio programado para un
// cliente. Guarda el tipo de servicio como la interfaz Servicio, así la orden
// calcula su costo sin saber si es de rastreros, voladores o roedores.
type OrdenServicio struct {
	id        int
	idCliente int
	idTecnico int // 0 = sin técnico asignado
	servicio  Servicio
	fecha     time.Time
	areaM2    float64
	estado    string
}

// NuevaOrden valida los datos y crea una orden en estado "programado".
// Que el cliente exista lo verifica main antes de llamar a esta función.
func NuevaOrden(idCliente int, tipo, fecha string, areaM2 float64) (*OrdenServicio, error) {
	if idCliente <= 0 {
		return nil, comun.Validacion("cliente", "el ID debe ser mayor que cero")
	}
	servicio, err := BuscarTipo(tipo)
	if err != nil {
		return nil, err
	}
	f, err := comun.Fecha("fecha del servicio", fecha)
	if err != nil {
		return nil, err
	}
	// Se calcula el costo una vez para validar el área con las reglas del
	// propio tipo de servicio (cada implementación valida a su manera).
	if _, err := servicio.CalcularCosto(areaM2); err != nil {
		return nil, err
	}
	return &OrdenServicio{
		idCliente: idCliente,
		servicio:  servicio,
		fecha:     f,
		areaM2:    areaM2,
		estado:    Programado,
	}, nil
}

// Getters.
func (o *OrdenServicio) ID() int            { return o.id }
func (o *OrdenServicio) IDCliente() int     { return o.idCliente }
func (o *OrdenServicio) IDTecnico() int     { return o.idTecnico }
func (o *OrdenServicio) Servicio() Servicio { return o.servicio }
func (o *OrdenServicio) Fecha() time.Time   { return o.fecha }
func (o *OrdenServicio) AreaM2() float64    { return o.areaM2 }
func (o *OrdenServicio) Estado() string     { return o.estado }

// Costo delega el cálculo en el tipo de servicio (polimorfismo): la orden no
// sabe ni necesita saber qué fórmula se aplica.
func (o *OrdenServicio) Costo() (float64, error) {
	return o.servicio.CalcularCosto(o.areaM2)
}

// AsignarTecnico asigna (o cambia) el técnico de la orden.
// Solo se permite mientras la orden está programada: una vez en curso,
// cambiar de técnico alteraría el registro de quién hizo el trabajo.
func (o *OrdenServicio) AsignarTecnico(idTecnico int) error {
	if idTecnico <= 0 {
		return comun.Validacion("técnico", "el ID debe ser mayor que cero")
	}
	if o.estado != Programado {
		return &comun.ErrEstado{Entidad: "servicio", ID: o.id, Actual: o.estado, Pedido: "cambiar el técnico"}
	}
	o.idTecnico = idTecnico
	return nil
}

// CambiarEstado mueve la orden al estado pedido si la máquina de estados lo
// permite. Además, una orden no puede pasar a "en curso" sin técnico ni antes
// de su fecha (no se inicia hoy un servicio programado para la otra semana).
// Recibe hoy como parámetro para que la regla se pueda probar con cualquier fecha.
func (o *OrdenServicio) CambiarEstado(nuevo string, hoy time.Time) error {
	nuevo = strings.ToLower(strings.TrimSpace(nuevo))
	if !puedePasar(o.estado, nuevo) {
		return &comun.ErrEstado{Entidad: "servicio", ID: o.id, Actual: o.estado, Pedido: "pasar a " + fmt.Sprintf("%q", nuevo)}
	}
	if nuevo == EnCurso && o.idTecnico == 0 {
		return comun.Validacion("técnico", "asigne un técnico antes de iniciar el servicio")
	}
	if nuevo == EnCurso && hoy.Before(o.fecha) {
		return comun.Validacion("fecha del servicio", "el servicio es el "+o.fecha.Format(comun.FormatoFecha)+": todavía no puede iniciar")
	}
	o.estado = nuevo
	return nil
}

// EstadosSiguientes devuelve a qué estados puede pasar la orden ahora.
// El menú lo usa para mostrar solo las opciones válidas.
func (o *OrdenServicio) EstadosSiguientes() []string {
	siguientes := transiciones[o.estado]
	copia := make([]string, len(siguientes))
	copy(copia, siguientes)
	return copia
}

// puedePasar indica si existe la transición de un estado a otro.
func puedePasar(desde, hacia string) bool {
	for _, permitido := range transiciones[desde] {
		if permitido == hacia {
			return true
		}
	}
	return false
}

// Alerta avisa si la orden sigue programada y su fecha ya pasó: es un
// servicio atrasado que hay que reprogramar o cancelar.
// Con este método OrdenServicio cumple la interfaz Alertable definida en main.
func (o *OrdenServicio) Alerta(hoy time.Time) (string, bool) {
	if o.estado == Programado && o.fecha.Before(hoy) {
		return fmt.Sprintf("Servicio #%d atrasado: estaba programado para el %s y no se ha iniciado",
			o.id, o.fecha.Format(comun.FormatoFecha)), true
	}
	return "", false
}

// String implementa fmt.Stringer.
func (o *OrdenServicio) String() string {
	tecnico := "sin técnico"
	if o.idTecnico != 0 {
		tecnico = fmt.Sprintf("técnico #%d", o.idTecnico)
	}
	costo, _ := o.Costo() // el área ya se validó al crear la orden
	return fmt.Sprintf("#%d %s | %s | cliente #%d | %.0f m² | USD %.2f | %s | %s",
		o.id, o.fecha.Format(comun.FormatoFecha), o.servicio.Nombre(), o.idCliente,
		o.areaM2, costo, tecnico, o.estado)
}

// ---------- Registro de órdenes ----------

// Registro guarda las órdenes de servicio en un map indexado por ID.
type Registro struct {
	ordenes     map[int]*OrdenServicio
	siguienteID int
}

// NuevoRegistro crea un registro vacío.
func NuevoRegistro() *Registro {
	return &Registro{ordenes: make(map[int]*OrdenServicio), siguienteID: 1}
}

// Agregar asigna un ID a la orden y la guarda.
func (r *Registro) Agregar(o *OrdenServicio) (int, error) {
	if o == nil {
		return 0, comun.Validacion("orden", "no se puede agregar una orden vacía")
	}
	o.id = r.siguienteID
	r.siguienteID++
	r.ordenes[o.id] = o
	return o.id, nil
}

// Buscar devuelve la orden con ese ID.
func (r *Registro) Buscar(id int) (*OrdenServicio, error) {
	o, ok := r.ordenes[id]
	if !ok {
		return nil, comun.NoEncontrado("servicio", id)
	}
	return o, nil
}

// ListarPorFecha devuelve la agenda de un día (AAAA-MM-DD) ordenada por ID.
func (r *Registro) ListarPorFecha(fecha string) ([]*OrdenServicio, error) {
	f, err := comun.Fecha("fecha", fecha)
	if err != nil {
		return nil, err
	}
	return r.listar(func(o *OrdenServicio) bool { return o.fecha.Equal(f) }), nil
}

// ListarTodas devuelve todas las órdenes ordenadas por ID.
func (r *Registro) ListarTodas() []*OrdenServicio {
	return r.listar(func(*OrdenServicio) bool { return true })
}

func (r *Registro) listar(incluir func(*OrdenServicio) bool) []*OrdenServicio {
	lista := make([]*OrdenServicio, 0, len(r.ordenes))
	for _, o := range r.ordenes {
		if incluir(o) {
			lista = append(lista, o)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}
