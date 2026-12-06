// Package servicios define los tipos de servicio que vende la empresa
// (a través de la interfaz Servicio) y las órdenes de servicio.
//
// Este archivo contiene la interfaz y sus tres implementaciones; las órdenes
// están en orden.go. El paquete no importa clientes ni tecnicos: main los
// coordina, así no hay dependencias circulares.
package servicios

import (
	"fmt"
	"math"
	"strings"

	"controlplagas/comun"
)

// costoMinimo es lo mínimo que se cobra por una visita, sin importar el área (USD).
const costoMinimo = 25.0

// areaMaxima evita costos absurdos por un error de digitación (p. ej. 50000
// en lugar de 500). Un área mayor debe cotizarse por separado.
const areaMaxima = 20000.0

// Servicio es la interfaz que cumple todo tipo de servicio de control de plagas.
//
// En el Autónomo 1 el costo salía de un map de tarifas y una sola fórmula para
// todos. Pero cada servicio se cobra distinto (los roedores llevan estaciones
// de cebo, los voladores usan nebulizadora). Con la interfaz, cada tipo tiene
// su propio CalcularCosto y el resto del sistema solo llama a
// servicio.CalcularCosto(m2) sin saber de qué tipo es: eso es polimorfismo.
//
// En Go la implementación es implícita: un tipo cumple la interfaz con solo
// tener estos cuatro métodos, sin escribir "implements".
type Servicio interface {
	Codigo() string      // clave corta: "rastreros", "voladores", "roedores"
	Nombre() string      // nombre para mostrar al usuario
	Descripcion() string // cómo se calcula el costo
	CalcularCosto(areaM2 float64) (float64, error)
}

// tarifaBase guarda lo que tienen en común los tres tipos de servicio.
// Go no tiene herencia: cada tipo "incrusta" (embedding) tarifaBase y así
// recibe sus métodos Codigo y Nombre. Es composición en lugar de herencia.
type tarifaBase struct {
	codigo   string
	nombre   string
	tarifaM2 float64 // USD por metro cuadrado
}

func (b tarifaBase) Codigo() string { return b.codigo }
func (b tarifaBase) Nombre() string { return b.nombre }

// validarArea es la regla común a todos los tipos: el área debe ser
// positiva y razonable.
func (b tarifaBase) validarArea(areaM2 float64) error {
	if err := comun.Positivo("área", areaM2); err != nil {
		return err
	}
	if areaM2 > areaMaxima {
		return comun.Validacion("área", fmt.Sprintf("no puede pasar de %.0f m² (cotice por separado)", areaMaxima))
	}
	return nil
}

// aplicarMinimo redondea a centavos y garantiza el costo mínimo por visita.
func aplicarMinimo(costo float64) float64 {
	costo = math.Round(costo*100) / 100
	return math.Max(costo, costoMinimo)
}

// ---------- Implementación 1: control de rastreros ----------

// ControlRastreros: cucarachas, hormigas y otros insectos rastreros.
// Regla propia: descuento por volumen del 10 % sobre los m² que pasan de 500,
// porque en áreas grandes el técnico rinde más por hora.
type ControlRastreros struct {
	tarifaBase
	umbralDescuento float64 // m² desde los que hay descuento
	descuento       float64 // 0.10 = 10 %
}

func (s ControlRastreros) Descripcion() string {
	return fmt.Sprintf("USD %.2f/m²; %.0f %% de descuento en los m² que pasan de %.0f",
		s.tarifaM2, s.descuento*100, s.umbralDescuento)
}

func (s ControlRastreros) CalcularCosto(areaM2 float64) (float64, error) {
	if err := s.validarArea(areaM2); err != nil {
		return 0, err
	}
	normal := math.Min(areaM2, s.umbralDescuento)
	exceso := math.Max(areaM2-s.umbralDescuento, 0)
	costo := normal*s.tarifaM2 + exceso*s.tarifaM2*(1-s.descuento)
	return aplicarMinimo(costo), nil
}

// ---------- Implementación 2: control de insectos voladores ----------

// ControlVoladores: moscas y mosquitos. Regla propia: cada visita suma un
// cargo fijo por el uso de la nebulizadora, sin importar el área.
type ControlVoladores struct {
	tarifaBase
	cargoNebulizacion float64 // USD por visita
}

func (s ControlVoladores) Descripcion() string {
	return fmt.Sprintf("USD %.2f/m² + USD %.2f fijos de nebulización", s.tarifaM2, s.cargoNebulizacion)
}

func (s ControlVoladores) CalcularCosto(areaM2 float64) (float64, error) {
	if err := s.validarArea(areaM2); err != nil {
		return 0, err
	}
	return aplicarMinimo(areaM2*s.tarifaM2 + s.cargoNebulizacion), nil
}

// ---------- Implementación 3: control de roedores ----------

// ControlRoedores: ratas y ratones. Regla propia: además del área se cobran
// las estaciones de cebo que se instalan, una por cada m2PorEstacion
// (redondeando hacia arriba: 150 m² necesitan 2 estaciones, no 1,5).
type ControlRoedores struct {
	tarifaBase
	m2PorEstacion  float64
	precioEstacion float64
}

func (s ControlRoedores) Descripcion() string {
	return fmt.Sprintf("USD %.2f/m² + 1 estación de cebo (USD %.2f) cada %.0f m²",
		s.tarifaM2, s.precioEstacion, s.m2PorEstacion)
}

// Estaciones devuelve cuántas estaciones de cebo se instalan en un área.
func (s ControlRoedores) Estaciones(areaM2 float64) int {
	return int(math.Ceil(areaM2 / s.m2PorEstacion))
}

func (s ControlRoedores) CalcularCosto(areaM2 float64) (float64, error) {
	if err := s.validarArea(areaM2); err != nil {
		return 0, err
	}
	costo := areaM2*s.tarifaM2 + float64(s.Estaciones(areaM2))*s.precioEstacion
	return aplicarMinimo(costo), nil
}

// Comprobación en tiempo de compilación: si a un tipo le faltara un método de
// la interfaz Servicio, el programa no compilaría y el error apuntaría aquí.
var (
	_ Servicio = ControlRastreros{}
	_ Servicio = ControlVoladores{}
	_ Servicio = ControlRoedores{}
)

// ---------- Catálogo ----------

// catalogo es un array con un valor de cada tipo, guardados como la interfaz
// Servicio. Las tarifas son las mismas del Autónomo 1 (0,80 / 0,70 / 0,50).
var catalogo = [3]Servicio{
	ControlRastreros{tarifaBase{"rastreros", "control de rastreros", 0.80}, 500, 0.10},
	ControlVoladores{tarifaBase{"voladores", "control de insectos voladores", 0.70}, 10},
	ControlRoedores{tarifaBase{"roedores", "control de roedores", 0.50}, 100, 4},
}

// Catalogo devuelve una copia de los tipos de servicio disponibles.
// Se devuelve una copia para que nadie pueda cambiar el array original
// desde fuera del paquete (encapsulación también del catálogo).
func Catalogo() []Servicio {
	copia := make([]Servicio, len(catalogo))
	copy(copia, catalogo[:])
	return copia
}

// BuscarTipo convierte lo que escribe el usuario en un Servicio del catálogo.
// Acepta "rastreros", "Control de rastreros", "insectos voladores", "ROEDORES"...
func BuscarTipo(texto string) (Servicio, error) {
	quitarTildes := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u")
	t := quitarTildes.Replace(strings.ToLower(strings.TrimSpace(texto)))
	// Se busca la raíz de la palabra para aceptar singular y plural
	// ("roedor" y "roedores"). El orden de raices sigue el del catálogo.
	raices := [3]string{"rastrero", "volador", "roedor"}
	for i, raiz := range raices {
		if strings.Contains(t, raiz) {
			return catalogo[i], nil
		}
	}
	return nil, comun.Validacion("tipo de servicio", fmt.Sprintf("%q no existe (use rastreros, voladores o roedores)", texto))
}
