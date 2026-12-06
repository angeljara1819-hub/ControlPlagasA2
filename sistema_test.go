package main

// Pruebas automáticas de las reglas principales. Se ejecutan con:
//
//	go test ./...
//
// Usan un reloj fijo (s.hoy) para que el resultado no dependa del día en que
// se ejecuten.

import (
	"errors"
	"testing"
	"time"

	"controlplagas/clientes"
	"controlplagas/comun"
	"controlplagas/productos"
	"controlplagas/servicios"
	"controlplagas/tecnicos"
)

var hoyPrueba = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

func sistemaDePrueba(t *testing.T) *Sistema {
	t.Helper()
	s := NuevoSistema()
	s.hoy = func() time.Time { return hoyPrueba }
	c, err := clientes.NuevoCliente("Panadería", "1790012345001", "022456789", "Quito", "comercial")
	if err != nil {
		t.Fatal(err)
	}
	s.clientes.Agregar(c)
	tec, err := tecnicos.NuevoTecnico("Luis", "1718293044", "rastreros")
	if err != nil {
		t.Fatal(err)
	}
	s.tecnicos.Agregar(tec)
	return s
}

func TestCostosPolimorfismo(t *testing.T) {
	casos := []struct {
		tipo  string
		area  float64
		costo float64
	}{
		{"rastreros", 10, 25},          // mínimo por visita
		{"rastreros", 120, 96},         // 120 × 0,80
		{"rastreros", 1200, 904},       // 500 × 0,80 + 700 × 0,72
		{"voladores", 90, 73},          // 90 × 0,70 + 10
		{"roedores", 850, 461},         // 850 × 0,50 + 9 estaciones × 4
		{"Control de ROEDOR", 150, 83}, // 75 + 2 estaciones × 4
	}
	for _, c := range casos {
		s, err := servicios.BuscarTipo(c.tipo)
		if err != nil {
			t.Fatalf("%s: %v", c.tipo, err)
		}
		costo, err := s.CalcularCosto(c.area)
		if err != nil || costo != c.costo {
			t.Errorf("%s %.0f m²: costo %.2f, error %v; se esperaba %.2f", c.tipo, c.area, costo, err, c.costo)
		}
	}
}

func TestErroresTipados(t *testing.T) {
	s := sistemaDePrueba(t)

	_, err := s.ProgramarServicio(99, "rastreros", "2026-12-01", 100, 1)
	if !errors.Is(err, comun.ErrNoEncontrado) {
		t.Errorf("cliente inexistente: se esperaba ErrNoEncontrado, llegó %v", err)
	}

	_, err = s.ProgramarServicio(1, "roedores", "2026-12-01", 100, 1)
	var ev *comun.ErrValidacion
	if !errors.As(err, &ev) || ev.Campo != "técnico" {
		t.Errorf("especialidad distinta: se esperaba ErrValidacion en técnico, llegó %v", err)
	}

	c, _ := clientes.NuevoCliente("Otro", "1790012345001", "022456789", "Quito", "comercial")
	if _, err := s.clientes.Agregar(c); !errors.Is(err, comun.ErrDuplicado) {
		t.Errorf("RUC repetido: se esperaba ErrDuplicado, llegó %v", err)
	}

	if _, err := tecnicos.NuevoTecnico("X", "1718293045", "general"); !errors.As(err, &ev) {
		t.Errorf("cédula con verificador malo: se esperaba ErrValidacion, llegó %v", err)
	}
}

func TestMaquinaDeEstados(t *testing.T) {
	s := sistemaDePrueba(t)
	futura, err := s.ProgramarServicio(1, "rastreros", "2026-12-10", 100, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CambiarEstadoServicio(futura.ID(), servicios.EnCurso); err == nil {
		t.Error("no debería iniciar un servicio con fecha futura")
	}

	o, _ := s.ProgramarServicio(1, "rastreros", "2026-12-01", 100, 1)
	var ee *comun.ErrEstado
	if err := s.CambiarEstadoServicio(o.ID(), servicios.Finalizado); !errors.As(err, &ee) {
		t.Errorf("programado → finalizado debería dar ErrEstado, llegó %v", err)
	}
	for _, e := range []string{servicios.EnCurso, servicios.Finalizado} {
		if err := s.CambiarEstadoServicio(o.ID(), e); err != nil {
			t.Fatalf("pasar a %s: %v", e, err)
		}
	}
	if len(o.EstadosSiguientes()) != 0 {
		t.Error("finalizado debería ser estado final")
	}

	tec, _ := s.tecnicos.Buscar(1)
	tec.Desactivar()
	o2, err := s.ProgramarServicio(1, "rastreros", "2026-12-01", 100, 1)
	if err == nil || o2 != nil {
		t.Error("no debería asignarse un técnico inactivo")
	}
}

func TestEncapsulacionStock(t *testing.T) {
	p, err := productos.NuevoProducto("Gel", "reg-1", "kg", 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.RegistrarConsumo(5); err == nil {
		t.Error("no debería consumir más del stock")
	}
	if p.Stock() != 2 {
		t.Errorf("un consumo rechazado no debe cambiar el stock: quedó %.2f", p.Stock())
	}
	p.RegistrarConsumo(1)
	if _, hay := p.Alerta(hoyPrueba); !hay {
		t.Error("con stock en el mínimo debería haber alerta")
	}
}

func TestInformesYAlertas(t *testing.T) {
	s := sistemaDePrueba(t)
	i, _ := s.ProgramarInspeccion(1, "2026-11-20")
	if err := i.RegistrarEntregaInforme("2026-11-21", hoyPrueba); err == nil {
		t.Error("no debería entregarse informe antes del resultado")
	}
	if err := i.RegistrarResultado("", false, hoyPrueba); err == nil {
		t.Error("no conforme sin hallazgos debería fallar")
	}
	if err := i.RegistrarResultado("Rastros", false, hoyPrueba); err != nil {
		t.Fatal(err)
	}
	if msg, hay := i.Alerta(hoyPrueba); !hay {
		t.Error("informe con límite 2026-11-25 debería estar vencido el 2026-12-01")
	} else {
		t.Log(msg)
	}
	if err := i.RegistrarEntregaInforme("2026-12-05", hoyPrueba); err == nil {
		t.Error("no debería aceptar una entrega en fecha futura")
	}
	if err := i.RegistrarEntregaInforme("2026-11-25", hoyPrueba); err != nil {
		t.Fatal(err)
	}
	if !i.InformeATiempo() {
		t.Error("entregado el día límite debería contar a tiempo")
	}

	futura, _ := s.ProgramarInspeccion(1, "2026-12-08")
	if err := futura.RegistrarResultado("", true, hoyPrueba); err == nil {
		t.Error("no debería registrar resultado de una visita futura")
	}
	if len(s.Alertas()) != 0 {
		t.Errorf("no deberían quedar alertas, hay: %v", s.Alertas())
	}
}

func TestCedulasDeEjemplo(t *testing.T) {
	for _, c := range []string{"1718293044", "1723456784", "1704567898", "1712345675"} {
		if _, err := comun.Cedula(c); err != nil {
			t.Errorf("%s: %v", c, err)
		}
	}
}
