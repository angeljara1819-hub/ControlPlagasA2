package main

// sistema.go define la clase Sistema, que reúne los cinco registros y
// coordina las operaciones que necesitan más de un paquete. También define
// la interfaz Alertable y el panel de alertas.

import (
	"fmt"
	"strings"
	"time"

	"controlplagas/clientes"
	"controlplagas/inspecciones"
	"controlplagas/productos"
	"controlplagas/servicios"
	"controlplagas/tecnicos"
)

// Alertable es la interfaz de todo lo que puede generar una alerta para el
// panel: un producto por reponer, un servicio atrasado, un informe vencido.
//
// Se define aquí, en main, que es quien la usa, y no en cada paquete: en Go
// la implementación es implícita, así que Producto, OrdenServicio e
// Inspeccion la cumplen con solo tener el método Alerta, sin importar main
// ni saber que esta interfaz existe.
//
// Recibe "hoy" como parámetro en lugar de llamar a time.Now() por dentro:
// así el resultado depende solo de los datos y se puede probar con
// cualquier fecha.
type Alertable interface {
	Alerta(hoy time.Time) (mensaje string, hayAlerta bool)
}

// Comprobación en tiempo de compilación: si alguna de estas clases dejara de
// cumplir la interfaz (por ejemplo, si se cambia la firma de Alerta), el
// programa no compila y el error aparece aquí, no cuando el usuario use el panel.
var (
	_ Alertable = (*productos.Producto)(nil)
	_ Alertable = (*servicios.OrdenServicio)(nil)
	_ Alertable = (*inspecciones.Inspeccion)(nil)
)

// Sistema agrupa los registros de la empresa (composición: el sistema "tiene"
// un registro de clientes, uno de técnicos, etc.). Reemplaza a las variables
// globales del Autónomo 1: ahora todo el estado está dentro de un objeto.
type Sistema struct {
	clientes     *clientes.Registro
	tecnicos     *tecnicos.Registro
	ordenes      *servicios.Registro
	inventario   *productos.Inventario
	inspecciones *inspecciones.Registro
	hoy          func() time.Time // reloj del sistema; se puede reemplazar en pruebas
}

// NuevoSistema crea un sistema con todos los registros vacíos.
func NuevoSistema() *Sistema {
	return &Sistema{
		clientes:     clientes.NuevoRegistro(),
		tecnicos:     tecnicos.NuevoRegistro(),
		ordenes:      servicios.NuevoRegistro(),
		inventario:   productos.NuevoInventario(),
		inspecciones: inspecciones.NuevoRegistro(),
		hoy:          fechaDeHoy,
	}
}

// fechaDeHoy devuelve la fecha actual sin hora y en UTC, igual que las fechas
// que se leen con comun.Fecha. Si se comparara con time.Now() tal cual, la
// hora y la zona horaria harían que "hoy" no sea igual a "hoy".
func fechaDeHoy() time.Time {
	t := time.Now()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// ---------- Operaciones que coordinan varios paquetes ----------

// ProgramarServicio crea una orden verificando, en este orden:
//  1. que el cliente exista (paquete clientes);
//  2. que el técnico exista (paquete tecnicos);
//  3. que los datos de la orden sean válidos (paquete servicios);
//  4. que el técnico esté activo y tenga la especialidad del servicio.
//
// Solo si todo pasa se guarda la orden. Cada error se envuelve con %w para
// agregar contexto sin perder el error original: el menú todavía puede
// reconocerlo con errors.Is / errors.As.
func (s *Sistema) ProgramarServicio(idCliente int, tipo, fecha string, areaM2 float64, idTecnico int) (*servicios.OrdenServicio, error) {
	if _, err := s.clientes.Buscar(idCliente); err != nil {
		return nil, fmt.Errorf("no se programó el servicio: %w", err)
	}
	tecnico, err := s.tecnicos.Buscar(idTecnico)
	if err != nil {
		return nil, fmt.Errorf("no se programó el servicio: %w", err)
	}
	orden, err := servicios.NuevaOrden(idCliente, tipo, fecha, areaM2)
	if err != nil {
		return nil, fmt.Errorf("no se programó el servicio: %w", err)
	}
	if err := tecnico.PuedeAtender(orden.Servicio().Codigo()); err != nil {
		return nil, fmt.Errorf("no se programó el servicio: %w", err)
	}
	if err := orden.AsignarTecnico(idTecnico); err != nil {
		return nil, fmt.Errorf("no se programó el servicio: %w", err)
	}
	if _, err := s.ordenes.Agregar(orden); err != nil {
		return nil, fmt.Errorf("no se programó el servicio: %w", err)
	}
	return orden, nil
}

// CambiarEstadoServicio cambia el estado de una orden. Si el servicio va a
// iniciar, vuelve a comprobar que su técnico siga activo: pudo desactivarse
// entre la programación y el día del servicio.
func (s *Sistema) CambiarEstadoServicio(idOrden int, estado string) error {
	orden, err := s.ordenes.Buscar(idOrden)
	if err != nil {
		return err
	}
	estado = strings.ToLower(strings.TrimSpace(estado))
	if estado == servicios.EnCurso && orden.IDTecnico() != 0 {
		tecnico, err := s.tecnicos.Buscar(orden.IDTecnico())
		if err != nil {
			return err
		}
		if err := tecnico.PuedeAtender(orden.Servicio().Codigo()); err != nil {
			return fmt.Errorf("reasigne el servicio a otro técnico: %w", err)
		}
	}
	return orden.CambiarEstado(estado, s.hoy())
}

// ProgramarInspeccion agenda una visita solo si el cliente existe.
func (s *Sistema) ProgramarInspeccion(idCliente int, fecha string) (*inspecciones.Inspeccion, error) {
	if _, err := s.clientes.Buscar(idCliente); err != nil {
		return nil, fmt.Errorf("no se programó la inspección: %w", err)
	}
	insp, err := inspecciones.NuevaInspeccion(idCliente, fecha)
	if err != nil {
		return nil, fmt.Errorf("no se programó la inspección: %w", err)
	}
	if _, err := s.inspecciones.Agregar(insp); err != nil {
		return nil, fmt.Errorf("no se programó la inspección: %w", err)
	}
	return insp, nil
}

// Alertas junta en un solo slice de Alertable objetos de tres clases
// distintas y les pregunta a todos lo mismo. Es polimorfismo: el for no sabe
// si tiene un producto, una orden o una inspección; cada uno responde con su
// propia regla.
func (s *Sistema) Alertas() []string {
	var fuentes []Alertable
	for _, p := range s.inventario.Listar() {
		fuentes = append(fuentes, p)
	}
	for _, o := range s.ordenes.ListarTodas() {
		fuentes = append(fuentes, o)
	}
	for _, i := range s.inspecciones.ListarTodas() {
		fuentes = append(fuentes, i)
	}

	hoy := s.hoy()
	var alertas []string
	for _, f := range fuentes {
		if mensaje, hay := f.Alerta(hoy); hay {
			alertas = append(alertas, mensaje)
		}
	}
	return alertas
}
