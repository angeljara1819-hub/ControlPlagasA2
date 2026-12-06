// PlagaControl: sistema de gestión de servicios de control de plagas.
//
// main.go arranca el programa y define el menú. Lo que hace cada opción está
// en menu.go, la coordinación entre paquetes en sistema.go y las reglas del
// negocio en las clases de cada paquete (clientes, tecnicos, servicios,
// productos, inspecciones).
package main

import (
	"fmt"
	"os"
)

// opcionMenu describe una opción: a qué grupo pertenece, qué tecla la activa,
// qué texto se muestra y qué método ejecuta.
type opcionMenu struct {
	grupo  string
	clave  string
	texto  string
	accion func()
}

// opciones arma el menú como un slice de opcionMenu. El mismo slice sirve
// para mostrar el menú y para ejecutar la opción elegida: agregar una opción
// nueva es agregar una línea aquí (en el Autónomo 1 había que tocar el
// switch y también la función que imprimía el menú).
func opciones(a *App) []opcionMenu {
	return []opcionMenu{
		{"CLIENTES Y TÉCNICOS", "1", "Registrar cliente", a.registrarCliente},
		{"CLIENTES Y TÉCNICOS", "2", "Listar clientes", a.listarClientes},
		{"CLIENTES Y TÉCNICOS", "3", "Modificar contacto de un cliente", a.modificarCliente},
		{"CLIENTES Y TÉCNICOS", "4", "Registrar técnico", a.registrarTecnico},
		{"CLIENTES Y TÉCNICOS", "5", "Listar técnicos", a.listarTecnicos},
		{"CLIENTES Y TÉCNICOS", "6", "Activar / desactivar técnico", a.activarTecnico},
		{"SERVICIOS", "7", "Programar servicio", a.programarServicio},
		{"SERVICIOS", "8", "Cambiar estado de un servicio", a.cambiarEstadoServicio},
		{"SERVICIOS", "9", "Agenda de servicios por fecha", a.agendaServicios},
		{"SERVICIOS", "10", "Cotizar servicio (compara los 3 tipos)", a.cotizarServicio},
		{"INVENTARIO DE PRODUCTOS", "11", "Registrar producto nuevo", a.registrarProducto},
		{"INVENTARIO DE PRODUCTOS", "12", "Ingresar stock (compra)", a.ingresarStock},
		{"INVENTARIO DE PRODUCTOS", "13", "Registrar consumo", a.registrarConsumo},
		{"INVENTARIO DE PRODUCTOS", "14", "Ver inventario y alertas de stock", a.verInventario},
		{"INSPECCIONES E INFORMES TÉCNICOS", "15", "Programar inspección", a.programarInspeccion},
		{"INSPECCIONES E INFORMES TÉCNICOS", "16", "Agenda de inspecciones por fecha", a.agendaInspecciones},
		{"INSPECCIONES E INFORMES TÉCNICOS", "17", "Inspecciones de un cliente", a.inspeccionesDeCliente},
		{"INSPECCIONES E INFORMES TÉCNICOS", "18", "Registrar resultado de inspección", a.registrarResultado},
		{"INSPECCIONES E INFORMES TÉCNICOS", "19", "Registrar entrega de informe técnico", a.registrarEntregaInforme},
		{"INSPECCIONES E INFORMES TÉCNICOS", "20", "Indicadores de calidad e informes", a.indicadores},
		{"GENERAL", "21", "Panel de alertas", a.panelAlertas},
	}
}

func main() {
	fmt.Println("=== PlagaControl · Gestión de servicios de control de plagas ===")
	sis := NuevoSistema()
	cargarDatosDeEjemplo(sis)

	app := NuevaApp(sis, os.Stdin)
	fmt.Println()
	app.panelAlertas()

	menu := opciones(app)
	// Un map de clave → acción permite encontrar la opción elegida
	// directamente, sin recorrer el slice cada vez.
	acciones := make(map[string]func(), len(menu))
	for _, op := range menu {
		acciones[op.clave] = op.accion
	}

	for {
		mostrarMenu(menu)
		clave := app.leer("Opción: ")
		if clave == "0" {
			fmt.Println("Hasta pronto.")
			return
		}
		accion, ok := acciones[clave]
		if !ok {
			fmt.Println("Opción no válida.")
			continue
		}
		ejecutarSeguro(accion)
	}
}

// ejecutarSeguro ejecuta una opción y, si ocurre un panic (un error de
// programación que no se previó), lo recupera con recover y muestra un
// mensaje en lugar de cerrar el programa. Sin esto, un solo fallo borraría
// todos los datos que están en memoria.
//
// Los errores esperados (datos inválidos, registros que no existen) NO llegan
// aquí: se devuelven como valores error y se muestran con mostrarError.
func ejecutarSeguro(accion func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("  ✗ Error inesperado:", r)
			fmt.Println("    La operación se canceló; los datos registrados se conservan.")
		}
	}()
	accion()
}

// mostrarMenu imprime las opciones agrupadas, en dos columnas.
func mostrarMenu(menu []opcionMenu) {
	grupoActual := ""
	columna := 0
	for _, op := range menu {
		if op.grupo != grupoActual {
			if columna == 1 {
				fmt.Println()
			}
			grupoActual = op.grupo
			columna = 0
			fmt.Printf("\n--- %s ---\n", grupoActual)
		}
		fmt.Printf("%3s. %-40s", op.clave, op.texto)
		columna++
		if columna == 2 {
			fmt.Println()
			columna = 0
		}
	}
	if columna == 1 {
		fmt.Println()
	}
	fmt.Println("  0. Salir")
}
