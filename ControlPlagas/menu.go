package main

// menu.go contiene lo que hace cada opción del menú: pide los datos, llama a
// los métodos de las clases y muestra el resultado o el error. No contiene
// reglas del negocio: esas viven en cada clase.

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"controlplagas/clientes"
	"controlplagas/comun"
	"controlplagas/productos"
	"controlplagas/servicios"
	"controlplagas/tecnicos"
)

// App es la interfaz de consola: tiene el sistema y la entrada del teclado.
type App struct {
	sis     *Sistema
	entrada *bufio.Scanner
}

// NuevaApp recibe la entrada como io.Reader (una interfaz de la librería
// estándar). En el programa se le pasa os.Stdin (el teclado), pero podría
// recibir un archivo o un texto, por ejemplo para probar el menú.
func NuevaApp(sis *Sistema, entrada io.Reader) *App {
	return &App{sis: sis, entrada: bufio.NewScanner(entrada)}
}

// ---------- Manejo de errores para el usuario ----------

// mostrarError traduce los errores del sistema a mensajes para el usuario.
//
// errors.As busca, dentro de la cadena de errores envueltos con %w, uno del
// tipo pedido y lo copia en la variable; errors.Is busca un error concreto.
// Así, aunque Sistema envuelva el error con "no se programó el servicio: ...",
// aquí se sigue sabiendo que la causa fue, por ejemplo, un dato no válido.
func mostrarError(err error) {
	if err == nil {
		return
	}
	var errValidacion *comun.ErrValidacion
	var errEstado *comun.ErrEstado
	switch {
	case errors.As(err, &errValidacion):
		fmt.Printf("  ✗ Revise el dato «%s»: %s\n", errValidacion.Campo, errValidacion.Motivo)
	case errors.As(err, &errEstado):
		fmt.Printf("  ✗ Operación no permitida: %s\n", errEstado)
	case errors.Is(err, comun.ErrNoEncontrado):
		fmt.Printf("  ✗ %s. Use las opciones de listar para ver los ID.\n", err)
	case errors.Is(err, comun.ErrDuplicado):
		fmt.Printf("  ✗ Registro repetido: %s\n", err)
	default:
		fmt.Println("  ✗ Error:", err)
	}
}

// ---------- Clientes y técnicos ----------

func (a *App) registrarCliente() {
	c, err := clientes.NuevoCliente(
		a.leer("Nombre o razón social: "),
		a.leer("RUC (13 dígitos): "),
		a.leer("Teléfono: "),
		a.leer("Dirección: "),
		a.leer("Tipo (residencial, comercial, industrial): "),
	)
	if err != nil {
		mostrarError(err)
		return
	}
	if _, err := a.sis.clientes.Agregar(c); err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Cliente registrado:", c)
}

func (a *App) listarClientes() {
	lista, err := a.sis.clientes.Listar(a.leer("Tipo (residencial, comercial, industrial o Enter = todos): "))
	if err != nil {
		mostrarError(err)
		return
	}
	imprimir("Clientes", lista)
}

// modificarCliente usa los setters: si el dato nuevo no es válido, el setter
// lo rechaza y el cliente conserva el dato anterior.
func (a *App) modificarCliente() {
	c, err := a.buscarCliente()
	if err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Cliente:", c)
	if tel := a.leer("Nuevo teléfono (Enter = no cambiar): "); tel != "" {
		if err := c.SetTelefono(tel); err != nil {
			mostrarError(err)
			return
		}
	}
	if dir := a.leer("Nueva dirección (Enter = no cambiar): "); dir != "" {
		if err := c.SetDireccion(dir); err != nil {
			mostrarError(err)
			return
		}
	}
	fmt.Println("Cliente actualizado:", c)
}

func (a *App) registrarTecnico() {
	t, err := tecnicos.NuevoTecnico(
		a.leer("Nombre completo: "),
		a.leer("Cédula (10 dígitos): "),
		a.leer("Especialidad (rastreros, voladores, roedores, general): "),
	)
	if err != nil {
		mostrarError(err)
		return
	}
	if _, err := a.sis.tecnicos.Agregar(t); err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Técnico registrado:", t)
}

func (a *App) listarTecnicos() {
	imprimir("Técnicos", a.sis.tecnicos.ListarTodos())
}

func (a *App) activarTecnico() {
	imprimir("Técnicos", a.sis.tecnicos.ListarTodos())
	id, err := a.leerEntero("ID del técnico: ")
	if err != nil {
		mostrarError(err)
		return
	}
	t, err := a.sis.tecnicos.Buscar(id)
	if err != nil {
		mostrarError(err)
		return
	}
	if t.EstaActivo() {
		t.Desactivar()
	} else {
		t.Activar()
	}
	fmt.Println("Técnico actualizado:", t)
}

// ---------- Servicios ----------

func (a *App) programarServicio() {
	imprimir("Clientes", a.listaClientes())
	idCliente, err := a.leerEntero("ID del cliente: ")
	if err != nil {
		mostrarError(err)
		return
	}
	imprimirCatalogo()
	tipo := a.leer("Tipo de servicio: ")
	fecha := a.leer("Fecha del servicio (AAAA-MM-DD): ")
	area, err := a.leerNumero("Área a tratar en m²: ")
	if err != nil {
		mostrarError(err)
		return
	}
	imprimir("Técnicos activos", a.sis.tecnicos.ListarActivos())
	idTecnico, err := a.leerEntero("ID del técnico: ")
	if err != nil {
		mostrarError(err)
		return
	}
	orden, err := a.sis.ProgramarServicio(idCliente, tipo, fecha, area, idTecnico)
	if err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Servicio programado:", orden)
}

// cambiarEstadoServicio muestra solo los estados a los que la orden puede
// pasar; aun así, la regla la valida la clase OrdenServicio.
func (a *App) cambiarEstadoServicio() {
	imprimir("Servicios", a.sis.ordenes.ListarTodas())
	id, err := a.leerEntero("ID del servicio: ")
	if err != nil {
		mostrarError(err)
		return
	}
	orden, err := a.sis.ordenes.Buscar(id)
	if err != nil {
		mostrarError(err)
		return
	}
	siguientes := orden.EstadosSiguientes()
	if len(siguientes) == 0 {
		fmt.Printf("El servicio #%d está %s: ya no cambia de estado.\n", id, orden.Estado())
		return
	}
	estado := a.leer(fmt.Sprintf("Nuevo estado (%s): ", strings.Join(siguientes, ", ")))
	if err := a.sis.CambiarEstadoServicio(id, estado); err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Servicio actualizado:", orden)
}

func (a *App) agendaServicios() {
	lista, err := a.sis.ordenes.ListarPorFecha(a.leer("Fecha (AAAA-MM-DD): "))
	if err != nil {
		mostrarError(err)
		return
	}
	imprimir("Agenda de servicios", lista)
}

// cotizarServicio calcula el costo de los tres tipos para la misma área.
// El for recorre un []servicios.Servicio y llama a CalcularCosto: cada tipo
// aplica su propia fórmula (polimorfismo mediante interfaces).
func (a *App) cotizarServicio() {
	area, err := a.leerNumero("Área en m²: ")
	if err != nil {
		mostrarError(err)
		return
	}
	if err := comun.Positivo("área", area); err != nil {
		mostrarError(err)
		return
	}
	fmt.Printf("--- Cotización para %.0f m² ---\n", area)
	for _, s := range servicios.Catalogo() {
		costo, err := s.CalcularCosto(area)
		if err != nil {
			mostrarError(err)
			return
		}
		fmt.Printf("%-32s USD %8.2f   (%s)\n", s.Nombre(), costo, s.Descripcion())
	}
}

// ---------- Inventario ----------

func (a *App) registrarProducto() {
	nombre := a.leer("Nombre del producto: ")
	registro := a.leer("Registro sanitario: ")
	unidad := a.leer("Unidad de medida (litros, kg, unidades): ")
	inicial, err := a.leerNumero("Stock inicial: ")
	if err != nil {
		mostrarError(err)
		return
	}
	minimo, err := a.leerNumero("Stock mínimo (nivel de alerta): ")
	if err != nil {
		mostrarError(err)
		return
	}
	p, err := productos.NuevoProducto(nombre, registro, unidad, inicial, minimo)
	if err != nil {
		mostrarError(err)
		return
	}
	if _, err := a.sis.inventario.Agregar(p); err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Producto registrado:", p)
	alertarStock(p)
}

// moverStock reúne lo común de ingresar stock y registrar consumo: elegir el
// producto, pedir la cantidad y mostrar el resultado. La operación concreta se
// recibe como función: p.IngresarStock o p.RegistrarConsumo.
func (a *App) moverStock(titulo string, operacion func(p *productos.Producto, cantidad float64) (float64, error)) {
	imprimir("Inventario", a.sis.inventario.Listar())
	id, err := a.leerEntero("ID del producto: ")
	if err != nil {
		mostrarError(err)
		return
	}
	p, err := a.sis.inventario.Buscar(id)
	if err != nil {
		mostrarError(err)
		return
	}
	cantidad, err := a.leerNumero("Cantidad: ")
	if err != nil {
		mostrarError(err)
		return
	}
	stock, err := operacion(p, cantidad)
	if err != nil {
		mostrarError(err)
		return
	}
	fmt.Printf("%s registrado. Stock actual: %.2f %s\n", titulo, stock, p.Unidad())
	alertarStock(p)
}

func (a *App) ingresarStock() {
	a.moverStock("Ingreso", (*productos.Producto).IngresarStock)
}

func (a *App) registrarConsumo() {
	a.moverStock("Consumo", (*productos.Producto).RegistrarConsumo)
}

func (a *App) verInventario() {
	imprimir("Inventario", a.sis.inventario.Listar())
	imprimir("Productos por reponer", a.sis.inventario.BajoMinimo())
}

func alertarStock(p *productos.Producto) {
	if p.NecesitaReposicion() {
		fmt.Printf("  ⚠ ALERTA de desabastecimiento: %s está en nivel %s\n", p.Nombre(), p.Nivel())
	}
}

// ---------- Inspecciones e informes ----------

func (a *App) programarInspeccion() {
	imprimir("Clientes", a.listaClientes())
	idCliente, err := a.leerEntero("ID del cliente: ")
	if err != nil {
		mostrarError(err)
		return
	}
	insp, err := a.sis.ProgramarInspeccion(idCliente, a.leer("Fecha de la visita (AAAA-MM-DD): "))
	if err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Inspección programada:", insp)
}

func (a *App) agendaInspecciones() {
	lista, err := a.sis.inspecciones.AgendaPorFecha(a.leer("Fecha (AAAA-MM-DD): "))
	if err != nil {
		mostrarError(err)
		return
	}
	imprimir("Agenda de inspecciones", lista)
}

func (a *App) inspeccionesDeCliente() {
	c, err := a.buscarCliente()
	if err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Cliente:", c)
	imprimir("Inspecciones", a.sis.inspecciones.ListarPorCliente(c.ID()))
	fmt.Printf("Informes entregados a tiempo: %.1f %%\n", a.sis.inspecciones.CumplimientoInformes(c.ID()))
}

func (a *App) registrarResultado() {
	id, err := a.leerEntero("ID de la inspección: ")
	if err != nil {
		mostrarError(err)
		return
	}
	insp, err := a.sis.inspecciones.Buscar(id)
	if err != nil {
		mostrarError(err)
		return
	}
	conforme := strings.ToLower(a.leer("¿Conforme? (s/n): ")) == "s"
	hallazgos := a.leer("Hallazgos (obligatorio si no es conforme): ")
	if err := insp.RegistrarResultado(hallazgos, conforme, a.sis.hoy()); err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Resultado registrado:", insp)
}

func (a *App) registrarEntregaInforme() {
	imprimir("Informes pendientes", a.sis.inspecciones.InformesPendientes())
	id, err := a.leerEntero("ID de la inspección: ")
	if err != nil {
		mostrarError(err)
		return
	}
	insp, err := a.sis.inspecciones.Buscar(id)
	if err != nil {
		mostrarError(err)
		return
	}
	if err := insp.RegistrarEntregaInforme(a.leer("Fecha de entrega (AAAA-MM-DD): "), a.sis.hoy()); err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Entrega registrada:", insp)
}

func (a *App) indicadores() {
	fmt.Printf("Inspecciones conformes: %.1f %%\n", a.sis.inspecciones.CumplimientoCalidad())
	fmt.Printf("Informes técnicos entregados a tiempo: %.1f %%\n", a.sis.inspecciones.CumplimientoInformes(0))
	imprimir("No conformidades", a.sis.inspecciones.NoConformes())
	imprimir("Informes pendientes de entrega", a.sis.inspecciones.InformesPendientes())
}

// ---------- Panel de alertas ----------

func (a *App) panelAlertas() {
	alertas := a.sis.Alertas()
	fmt.Printf("--- Panel de alertas al %s (%d) ---\n", a.sis.hoy().Format(comun.FormatoFecha), len(alertas))
	if len(alertas) == 0 {
		fmt.Println("Sin alertas.")
	}
	for _, m := range alertas {
		fmt.Println("  ⚠", m)
	}
}

// ---------- Lectura de datos ----------

// leer muestra un mensaje y devuelve la línea que escribe el usuario.
// Si la entrada se termina (Ctrl+D o fin de archivo), cierra el programa.
func (a *App) leer(mensaje string) string {
	fmt.Print(mensaje)
	if !a.entrada.Scan() {
		fmt.Println("\nFin de la entrada. Hasta pronto.")
		os.Exit(0)
	}
	return strings.TrimSpace(a.entrada.Text())
}

// leerNumero pide un número decimal. Acepta coma o punto ("3,5" o "3.5").
// En el Autónomo 1 un texto no numérico se convertía en 0 sin avisar; ahora
// devuelve un error que dice qué se escribió mal.
func (a *App) leerNumero(mensaje string) (float64, error) {
	texto := a.leer(mensaje)
	n, err := strconv.ParseFloat(strings.ReplaceAll(texto, ",", "."), 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, comun.Validacion("número", fmt.Sprintf("%q no es un número", texto))
	}
	return n, nil
}

// leerEntero pide un número entero, como un ID.
func (a *App) leerEntero(mensaje string) (int, error) {
	texto := a.leer(mensaje)
	n, err := strconv.Atoi(texto)
	if err != nil {
		return 0, comun.Validacion("ID", fmt.Sprintf("%q no es un número entero", texto))
	}
	return n, nil
}

// buscarCliente pide un ID de cliente y lo busca.
func (a *App) buscarCliente() (*clientes.Cliente, error) {
	id, err := a.leerEntero("ID del cliente: ")
	if err != nil {
		return nil, err
	}
	return a.sis.clientes.Buscar(id)
}

// listaClientes devuelve todos los clientes (el filtro vacío nunca falla).
func (a *App) listaClientes() []*clientes.Cliente {
	lista, _ := a.sis.clientes.Listar("")
	return lista
}

// ---------- Impresión ----------

// imprimir muestra una lista con su título. Es una función genérica: T puede
// ser cualquier tipo que cumpla la interfaz fmt.Stringer (que tenga String()).
// Así la misma función imprime clientes, técnicos, órdenes, productos e
// inspecciones.
func imprimir[T fmt.Stringer](titulo string, lista []T) {
	fmt.Printf("--- %s (%d) ---\n", titulo, len(lista))
	if len(lista) == 0 {
		fmt.Println("(sin resultados)")
	}
	for _, elemento := range lista {
		fmt.Println(elemento)
	}
}

func imprimirCatalogo() {
	fmt.Println("--- Tipos de servicio ---")
	for _, s := range servicios.Catalogo() {
		fmt.Printf("%-10s %s: %s\n", s.Codigo(), s.Nombre(), s.Descripcion())
	}
}
