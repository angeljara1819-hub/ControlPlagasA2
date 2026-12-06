package main

// datos.go carga datos de ejemplo al iniciar, para poder probar el sistema
// sin registrar todo a mano. Las fechas se calculan a partir de hoy, así las
// agendas y las alertas tienen sentido el día que se ejecute el programa.
//
// Al final se intentan algunas operaciones inválidas a propósito: sirven para
// ver el manejo de errores en acción apenas arranca el programa.

import (
	"fmt"

	"controlplagas/clientes"
	"controlplagas/productos"
	"controlplagas/tecnicos"
)

func cargarDatosDeEjemplo(s *Sistema) {
	hoy := s.hoy()
	// dia(n) devuelve la fecha de hoy + n días en texto AAAA-MM-DD.
	dia := func(n int) string { return hoy.AddDate(0, 0, n).Format("2006-01-02") }

	// Clientes
	c1 := agregarCliente(s, "Panadería El Trigal", "1790012345001", "022456789", "Av. América N34-12", clientes.Comercial)
	c2 := agregarCliente(s, "María Torres", "1712345678001", "0998765432", "Conocoto, calle B 15", clientes.Residencial)
	c3 := agregarCliente(s, "Bodegas Andinas S.A.", "1791234567001", "022987654", "Parque Industrial Sur", clientes.Industrial)

	// Técnicos (cédulas con dígito verificador válido)
	t1 := agregarTecnico(s, "Luis Paredes", "1718293044", tecnicos.Rastreros)
	t2 := agregarTecnico(s, "Andrea Cuenca", "1723456784", tecnicos.Roedores)
	t3 := agregarTecnico(s, "Jorge Vaca", "1704567898", tecnicos.General)

	// Productos (el rodenticida empieza bajo su mínimo para que haya alerta)
	agregarProducto(s, "Insecticida piretroide", "REG-INS-0451", "litros", 12, 4)
	agregarProducto(s, "Rodenticida en bloque", "REG-ROD-0213", "kg", 3.5, 5)
	agregarProducto(s, "Cebo en gel para cucarachas", "REG-INS-0388", "kg", 2, 0.5)

	// Servicios: dos ya finalizados, uno atrasado, uno hoy y uno mañana
	s1 := programarServicio(s, c1, "rastreros", dia(-2), 120, t1)
	s2 := programarServicio(s, c3, "roedores", dia(-2), 850, t2)
	programarServicio(s, c2, "voladores", dia(-1), 90, t3) // queda atrasado: genera alerta
	programarServicio(s, c1, "rastreros", dia(0), 120, t1)
	programarServicio(s, c3, "roedores", dia(1), 850, t2)
	finalizarServicio(s, s1)
	finalizarServicio(s, s2)

	// Inspecciones
	i1 := programarInspeccion(s, c1, dia(-8)) // conforme, informe a tiempo
	registrarResultado(s, i1, "", true)
	registrarEntregaInforme(s, i1, dia(-5))
	i2 := programarInspeccion(s, c3, dia(-8)) // no conforme, informe vencido
	registrarResultado(s, i2, "Rastros activos de roedores en bodega posterior", false)
	i3 := programarInspeccion(s, c3, dia(-2)) // conforme, informe por entregar
	registrarResultado(s, i3, "", true)
	programarInspeccion(s, c3, dia(5)) // visita de seguimiento

	fmt.Println("Datos de ejemplo cargados.")
	fmt.Println("\nPrueba de validaciones (estos errores son esperados):")
	_, err := s.clientes.Agregar(mustCliente("Cliente repetido", "1790012345001", "022456789", "Quito", "comercial"))
	mostrarError(err)
	_, err = tecnicos.NuevoTecnico("Cédula mal digitada", "1718293045", "general")
	mostrarError(err)
	_, err = s.ProgramarServicio(99, "rastreros", dia(0), 100, t1)
	mostrarError(err)
	_, err = s.ProgramarServicio(c2, "rastreros", dia(0), 100, t2)
	mostrarError(err)
	err = s.CambiarEstadoServicio(s1, "en curso")
	mostrarError(err)
}

// ---------- Ayudantes para cargar los datos ----------
// Si un dato de ejemplo fallara, se muestra el error y se continúa: un dato
// de ejemplo malo no debe impedir que el programa arranque.

func agregarCliente(s *Sistema, nombre, ruc, telefono, direccion, tipo string) int {
	c, err := clientes.NuevoCliente(nombre, ruc, telefono, direccion, tipo)
	if err != nil {
		mostrarError(err)
		return 0
	}
	id, err := s.clientes.Agregar(c)
	if err != nil {
		mostrarError(err)
	}
	return id
}

// mustCliente crea un cliente que se sabe válido; solo se usa en los datos de
// ejemplo. Si fallara, es un error de programación y se detiene con panic.
func mustCliente(nombre, ruc, telefono, direccion, tipo string) *clientes.Cliente {
	c, err := clientes.NuevoCliente(nombre, ruc, telefono, direccion, tipo)
	if err != nil {
		panic(err)
	}
	return c
}

func agregarTecnico(s *Sistema, nombre, cedula, especialidad string) int {
	t, err := tecnicos.NuevoTecnico(nombre, cedula, especialidad)
	if err != nil {
		mostrarError(err)
		return 0
	}
	id, err := s.tecnicos.Agregar(t)
	if err != nil {
		mostrarError(err)
	}
	return id
}

func agregarProducto(s *Sistema, nombre, registro, unidad string, stock, minimo float64) {
	p, err := productos.NuevoProducto(nombre, registro, unidad, stock, minimo)
	if err != nil {
		mostrarError(err)
		return
	}
	if _, err := s.inventario.Agregar(p); err != nil {
		mostrarError(err)
	}
}

func programarServicio(s *Sistema, idCliente int, tipo, fecha string, area float64, idTecnico int) int {
	o, err := s.ProgramarServicio(idCliente, tipo, fecha, area, idTecnico)
	if err != nil {
		mostrarError(err)
		return 0
	}
	return o.ID()
}

// finalizarServicio lleva la orden de "programado" a "finalizado" pasando por
// "en curso", como exige la máquina de estados.
func finalizarServicio(s *Sistema, idOrden int) {
	for _, estado := range []string{"en curso", "finalizado"} {
		if err := s.CambiarEstadoServicio(idOrden, estado); err != nil {
			mostrarError(err)
			return
		}
	}
}

func programarInspeccion(s *Sistema, idCliente int, fecha string) int {
	i, err := s.ProgramarInspeccion(idCliente, fecha)
	if err != nil {
		mostrarError(err)
		return 0
	}
	return i.ID()
}

func registrarResultado(s *Sistema, idInspeccion int, hallazgos string, conforme bool) {
	i, err := s.inspecciones.Buscar(idInspeccion)
	if err == nil {
		err = i.RegistrarResultado(hallazgos, conforme, s.hoy())
	}
	if err != nil {
		mostrarError(err)
	}
}

func registrarEntregaInforme(s *Sistema, idInspeccion int, fecha string) {
	i, err := s.inspecciones.Buscar(idInspeccion)
	if err == nil {
		err = i.RegistrarEntregaInforme(fecha, s.hoy())
	}
	if err != nil {
		mostrarError(err)
	}
}
