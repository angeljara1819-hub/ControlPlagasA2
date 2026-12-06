// Package inspecciones define la clase Inspeccion (visitas de inspección a los
// clientes y el informe técnico que se les entrega después) y su Registro.
//
// Ciclo de una inspección: se programa con fecha de visita, se registra su
// resultado (conforme o no conforme) y se registra la entrega del informe
// técnico, que debe hacerse dentro del plazo (plazoInformeDias).
package inspecciones

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"controlplagas/comun"
)

// Estados de una inspección.
const (
	Programada = "programada"
	Realizada  = "realizada"
)

// plazoInformeDias son los días que tiene la empresa para entregar el informe
// técnico al cliente, contados desde la fecha de la visita.
const plazoInformeDias = 5

// Inspeccion es la clase que representa una visita de inspección.
//
// Encapsulación: no hay setters para el estado, el resultado ni la fecha del
// informe. Solo cambian con RegistrarResultado y RegistrarEntregaInforme, que
// obligan a seguir el ciclo en orden (no se entrega informe de una visita que
// no se hizo, ni se registra dos veces el resultado).
type Inspeccion struct {
	id           int
	idCliente    int
	fechaVisita  time.Time
	estado       string
	hallazgos    string
	conforme     bool
	fechaInforme time.Time // valor cero (IsZero) = informe todavía no entregado
}

// NuevaInspeccion valida los datos y crea una inspección programada.
func NuevaInspeccion(idCliente int, fechaVisita string) (*Inspeccion, error) {
	if idCliente <= 0 {
		return nil, comun.Validacion("cliente", "el ID debe ser mayor que cero")
	}
	f, err := comun.Fecha("fecha de visita", fechaVisita)
	if err != nil {
		return nil, err
	}
	return &Inspeccion{idCliente: idCliente, fechaVisita: f, estado: Programada}, nil
}

// Getters.
func (i *Inspeccion) ID() int                { return i.id }
func (i *Inspeccion) IDCliente() int         { return i.idCliente }
func (i *Inspeccion) FechaVisita() time.Time { return i.fechaVisita }
func (i *Inspeccion) Estado() string         { return i.estado }
func (i *Inspeccion) Hallazgos() string      { return i.hallazgos }
func (i *Inspeccion) EsConforme() bool       { return i.conforme }

// RegistrarResultado registra lo encontrado en la visita y marca la
// inspección como realizada. Reglas:
//   - solo una vez (una inspección realizada no cambia su resultado);
//   - no antes de la fecha de visita: no hay resultado de una visita futura;
//   - si no es conforme, los hallazgos son obligatorios: sin ellos no se
//     puede planificar la acción correctiva.
//
// Recibe la fecha de hoy como parámetro (en lugar de usar time.Now) para que
// la regla se pueda probar con cualquier fecha.
func (i *Inspeccion) RegistrarResultado(hallazgos string, conforme bool, hoy time.Time) error {
	if i.estado != Programada {
		return &comun.ErrEstado{Entidad: "inspección", ID: i.id, Actual: i.estado, Pedido: "registrar otro resultado"}
	}
	if hoy.Before(i.fechaVisita) {
		return comun.Validacion("fecha de visita", "la visita es el "+i.fechaVisita.Format(comun.FormatoFecha)+": todavía no se puede registrar su resultado")
	}
	hallazgos = strings.TrimSpace(hallazgos)
	if !conforme && hallazgos == "" {
		return comun.Validacion("hallazgos", "una inspección no conforme debe describir lo encontrado")
	}
	i.hallazgos = hallazgos
	i.conforme = conforme
	i.estado = Realizada
	return nil
}

// RegistrarEntregaInforme registra la fecha (AAAA-MM-DD) en que se entregó el
// informe técnico. Reglas: la visita debe estar realizada, el informe no puede
// entregarse dos veces y la fecha debe estar entre la visita y hoy (no se
// registra una entrega que todavía no ocurre).
func (i *Inspeccion) RegistrarEntregaInforme(fechaEntrega string, hoy time.Time) error {
	if i.estado != Realizada {
		return &comun.ErrEstado{Entidad: "inspección", ID: i.id, Actual: i.estado, Pedido: "entregar el informe antes de registrar el resultado"}
	}
	if !i.fechaInforme.IsZero() {
		return &comun.ErrEstado{Entidad: "inspección", ID: i.id, Actual: "con informe entregado el " + i.fechaInforme.Format(comun.FormatoFecha), Pedido: "entregarlo otra vez"}
	}
	f, err := comun.Fecha("fecha de entrega", fechaEntrega)
	if err != nil {
		return err
	}
	if f.Before(i.fechaVisita) {
		return comun.Validacion("fecha de entrega", "el informe no puede entregarse antes de la visita")
	}
	if f.After(hoy) {
		return comun.Validacion("fecha de entrega", "no puede ser una fecha futura")
	}
	i.fechaInforme = f
	return nil
}

// FechaLimite devuelve la fecha máxima para entregar el informe:
// fecha de visita + plazoInformeDias. AddDate maneja solo los cambios de mes
// y de año (28 de noviembre + 5 días = 3 de diciembre).
func (i *Inspeccion) FechaLimite() time.Time {
	return i.fechaVisita.AddDate(0, 0, plazoInformeDias)
}

// InformePendiente indica si la visita se hizo pero el informe no se entregó.
func (i *Inspeccion) InformePendiente() bool {
	return i.estado == Realizada && i.fechaInforme.IsZero()
}

// InformeATiempo indica si el informe se entregó hasta la fecha límite
// (inclusive). Un informe no entregado no está a tiempo.
func (i *Inspeccion) InformeATiempo() bool {
	return !i.fechaInforme.IsZero() && !i.fechaInforme.After(i.FechaLimite())
}

// Alerta avisa los informes pendientes: "VENCIDO" si ya pasó la fecha límite,
// o cuántos días quedan. Cumple la interfaz Alertable definida en main.
func (i *Inspeccion) Alerta(hoy time.Time) (string, bool) {
	if !i.InformePendiente() {
		return "", false
	}
	limite := i.FechaLimite()
	if hoy.After(limite) {
		return fmt.Sprintf("Inspección #%d: informe técnico VENCIDO (límite %s)",
			i.id, limite.Format(comun.FormatoFecha)), true
	}
	// Se resta en horas y se divide para 24 porque time no tiene "días entre fechas".
	dias := int(limite.Sub(hoy).Hours() / 24)
	return fmt.Sprintf("Inspección #%d: informe técnico pendiente, quedan %d día(s) (límite %s)",
		i.id, dias, limite.Format(comun.FormatoFecha)), true
}

// String implementa fmt.Stringer.
func (i *Inspeccion) String() string {
	linea := fmt.Sprintf("#%d visita %s | cliente #%d | %s",
		i.id, i.fechaVisita.Format(comun.FormatoFecha), i.idCliente, i.estado)
	if i.estado == Programada {
		return linea
	}
	if i.conforme {
		linea += " | conforme"
	} else {
		linea += " | NO conforme: " + i.hallazgos
	}
	if i.fechaInforme.IsZero() {
		return linea + " | informe PENDIENTE, límite " + i.FechaLimite().Format(comun.FormatoFecha)
	}
	plazo := "a tiempo"
	if !i.InformeATiempo() {
		plazo = "fuera de plazo"
	}
	return linea + fmt.Sprintf(" | informe entregado %s (%s)", i.fechaInforme.Format(comun.FormatoFecha), plazo)
}

// ---------- Registro de inspecciones ----------

// Registro guarda las inspecciones en un map indexado por ID.
type Registro struct {
	inspecciones map[int]*Inspeccion
	siguienteID  int
}

// NuevoRegistro crea un registro vacío.
func NuevoRegistro() *Registro {
	return &Registro{inspecciones: make(map[int]*Inspeccion), siguienteID: 1}
}

// Agregar asigna un ID a la inspección y la guarda.
func (r *Registro) Agregar(i *Inspeccion) (int, error) {
	if i == nil {
		return 0, comun.Validacion("inspección", "no se puede agregar una inspección vacía")
	}
	i.id = r.siguienteID
	r.siguienteID++
	r.inspecciones[i.id] = i
	return i.id, nil
}

// Buscar devuelve la inspección con ese ID.
func (r *Registro) Buscar(id int) (*Inspeccion, error) {
	i, ok := r.inspecciones[id]
	if !ok {
		return nil, comun.NoEncontrado("inspección", id)
	}
	return i, nil
}

// AgendaPorFecha devuelve las inspecciones de un día (AAAA-MM-DD).
func (r *Registro) AgendaPorFecha(fecha string) ([]*Inspeccion, error) {
	f, err := comun.Fecha("fecha", fecha)
	if err != nil {
		return nil, err
	}
	return r.listar(func(i *Inspeccion) bool { return i.fechaVisita.Equal(f) }), nil
}

// ListarPorCliente devuelve todas las inspecciones de un cliente.
func (r *Registro) ListarPorCliente(idCliente int) []*Inspeccion {
	return r.listar(func(i *Inspeccion) bool { return i.idCliente == idCliente })
}

// ListarTodas devuelve todas las inspecciones.
func (r *Registro) ListarTodas() []*Inspeccion {
	return r.listar(func(*Inspeccion) bool { return true })
}

// InformesPendientes devuelve las inspecciones realizadas sin informe entregado.
func (r *Registro) InformesPendientes() []*Inspeccion {
	return r.listar((*Inspeccion).InformePendiente)
}

// NoConformes devuelve las inspecciones no conformes, para dar seguimiento a
// las acciones correctivas.
func (r *Registro) NoConformes() []*Inspeccion {
	return r.listar(func(i *Inspeccion) bool { return i.estado == Realizada && !i.conforme })
}

// CumplimientoCalidad devuelve el % de inspecciones realizadas que fueron conformes.
func (r *Registro) CumplimientoCalidad() float64 {
	realizadas, conformes := 0, 0
	for _, i := range r.inspecciones {
		if i.estado == Realizada {
			realizadas++
			if i.conforme {
				conformes++
			}
		}
	}
	return porcentaje(conformes, realizadas)
}

// CumplimientoInformes devuelve el % de inspecciones realizadas cuyo informe
// se entregó a tiempo. Con idCliente 0 calcula el indicador de todos.
//
// Los informes pendientes cuentan como "no a tiempo": así el indicador no
// mejora artificialmente por dejar de entregar informes.
func (r *Registro) CumplimientoInformes(idCliente int) float64 {
	realizadas, aTiempo := 0, 0
	for _, i := range r.inspecciones {
		if i.estado != Realizada || (idCliente != 0 && i.idCliente != idCliente) {
			continue
		}
		realizadas++
		if i.InformeATiempo() {
			aTiempo++
		}
	}
	return porcentaje(aTiempo, realizadas)
}

// porcentaje calcula parte / total * 100; devuelve 0 si no hay datos, para
// no dividir para cero.
func porcentaje(parte, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(parte) / float64(total) * 100
}

func (r *Registro) listar(incluir func(*Inspeccion) bool) []*Inspeccion {
	lista := make([]*Inspeccion, 0, len(r.inspecciones))
	for _, i := range r.inspecciones {
		if incluir(i) {
			lista = append(lista, i)
		}
	}
	sort.Slice(lista, func(a, b int) bool { return lista[a].id < lista[b].id })
	return lista
}
