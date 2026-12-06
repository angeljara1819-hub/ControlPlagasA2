package comun

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// FormatoFecha es el formato de fecha de todo el sistema (AAAA-MM-DD).
// En Go el formato se escribe con la fecha de referencia 2006-01-02.
const FormatoFecha = "2006-01-02"

// Las funciones de este archivo validan un dato y lo devuelven ya limpio
// (sin espacios sobrantes, en minúsculas, convertido a time.Time...). Si el
// dato no sirve devuelven un *ErrValidacion con el nombre del campo.
// Así los constructores de cada struct (NuevoCliente, NuevoTecnico...) no
// repiten las mismas reglas.

// Texto exige que el texto no quede vacío y que no pase de maxLen caracteres.
func Texto(campo, valor string, maxLen int) (string, error) {
	valor = strings.TrimSpace(valor)
	if valor == "" {
		return "", Validacion(campo, "es obligatorio")
	}
	// Se cuentan runas y no bytes: "Peña" tiene 4 letras pero 5 bytes.
	if len([]rune(valor)) > maxLen {
		return "", Validacion(campo, fmt.Sprintf("no puede pasar de %d caracteres", maxLen))
	}
	return valor, nil
}

// Opcion exige que el valor (sin importar mayúsculas) sea uno de los permitidos.
func Opcion(campo, valor string, permitidos []string) (string, error) {
	valor = strings.ToLower(strings.TrimSpace(valor))
	for _, p := range permitidos {
		if valor == p {
			return valor, nil
		}
	}
	return "", Validacion(campo, fmt.Sprintf("%q no es válido (use: %s)", valor, strings.Join(permitidos, ", ")))
}

// SoloDigitos indica si el texto está formado solo por dígitos del 0 al 9.
func SoloDigitos(texto string) bool {
	if texto == "" {
		return false
	}
	for _, c := range texto {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// Telefono acepta teléfonos fijos (9 dígitos, p. ej. 022456789) y celulares
// (10 dígitos, p. ej. 0998765432) de Ecuador. Ignora espacios y guiones.
func Telefono(valor string) (string, error) {
	limpio := strings.NewReplacer(" ", "", "-", "").Replace(valor)
	if !SoloDigitos(limpio) || (len(limpio) != 9 && len(limpio) != 10) || limpio[0] != '0' {
		return "", Validacion("teléfono", "debe empezar con 0 y tener 9 dígitos (fijo) o 10 (celular)")
	}
	return limpio, nil
}

// codigoProvincia comprueba los dos primeros dígitos de una cédula o un RUC:
// 01 a 24 son las provincias de Ecuador y 30 se usa para ecuatorianos
// registrados en el exterior.
func codigoProvincia(digitos string) bool {
	p, _ := strconv.Atoi(digitos[:2]) // ya se comprobó que son dígitos
	return (p >= 1 && p <= 24) || p == 30
}

// Cedula valida una cédula ecuatoriana con el algoritmo del Registro Civil
// (módulo 10):
//
//  1. Debe tener 10 dígitos, provincia válida y tercer dígito menor que 6
//     (persona natural).
//  2. Los 9 primeros dígitos se multiplican, en orden, por 2,1,2,1,2,1,2,1,2.
//     Si un producto pasa de 9 se le resta 9.
//  3. Se suman los productos. El dígito verificador (el décimo) debe ser
//     lo que le falta a la suma para llegar a la siguiente decena
//     (0 si la suma ya es múltiplo de 10).
//
// Con esto el sistema detecta cédulas mal digitadas, que es el error más común
// al registrar a un técnico.
func Cedula(valor string) (string, error) {
	valor = strings.TrimSpace(valor)
	if len(valor) != 10 || !SoloDigitos(valor) {
		return "", Validacion("cédula", "debe tener 10 dígitos")
	}
	if !codigoProvincia(valor) || valor[2] >= '6' {
		return "", Validacion("cédula", "la provincia o el tercer dígito no son válidos")
	}
	suma := 0
	for i := 0; i < 9; i++ {
		d := int(valor[i] - '0')
		if i%2 == 0 { // posiciones 1, 3, 5, 7 y 9 se multiplican por 2
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		suma += d
	}
	verificador := (10 - suma%10) % 10
	if verificador != int(valor[9]-'0') {
		return "", Validacion("cédula", "el dígito verificador no coincide (revise si está bien escrita)")
	}
	return valor, nil
}

// RUC valida la forma de un RUC ecuatoriano: 13 dígitos, provincia válida y
// terminado en 001 (número de establecimiento).
//
// Límite conocido: no se verifica el dígito verificador, porque el SRI usa
// algoritmos distintos para personas naturales, sociedades privadas y entidades
// públicas; validarlo bien requiere distinguir los tres casos.
func RUC(valor string) (string, error) {
	valor = strings.TrimSpace(valor)
	if len(valor) != 13 || !SoloDigitos(valor) {
		return "", Validacion("RUC", "debe tener 13 dígitos")
	}
	if !codigoProvincia(valor) {
		return "", Validacion("RUC", "los dos primeros dígitos no corresponden a una provincia")
	}
	if !strings.HasSuffix(valor, "001") {
		return "", Validacion("RUC", "debe terminar en 001")
	}
	return valor, nil
}

// Fecha convierte un texto AAAA-MM-DD en time.Time. Guardar fechas como
// time.Time (y no como texto) permite sumar días y compararlas sin errores.
func Fecha(campo, texto string) (time.Time, error) {
	f, err := time.Parse(FormatoFecha, strings.TrimSpace(texto))
	if err != nil {
		return time.Time{}, Validacion(campo, "use el formato AAAA-MM-DD, p. ej. 2026-12-01")
	}
	return f, nil
}

// Positivo exige un número mayor que cero (cantidades, áreas).
func Positivo(campo string, n float64) error {
	if n <= 0 {
		return Validacion(campo, "debe ser mayor que cero")
	}
	return nil
}

// NoNegativo exige un número mayor o igual que cero (stock inicial, stock mínimo).
func NoNegativo(campo string, n float64) error {
	if n < 0 {
		return Validacion(campo, "no puede ser negativo")
	}
	return nil
}
