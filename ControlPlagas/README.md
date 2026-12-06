# PlagaControl

Sistema de gestión de servicios de control de plagas, escrito en Go.

| | |
|---|---|
| **Estudiante** | Angel Gabriel Jara Elizalde |
| **Asignatura** | Programación Orientada a Objetos (Go) · UIDE |
| **Facilitador** | Carlos Arévalo |
| **Etapa actual** | Aprendizaje Autónomo 2 · Desarrollo del sistema (diciembre 2026) |

> **Documento del Paso 1:** las clases del sistema, cómo se usan, el porqué de las decisiones de diseño, las fuentes y las conclusiones están en [DISENO.md](DISENO.md).

## Objetivo

Organizar la operación de una empresa de control de plagas: registrar clientes y técnicos, programar y dar seguimiento a los servicios (control de rastreros, control de insectos voladores y control de roedores), controlar el inventario de productos químicos con alertas de desabastecimiento, y programar las inspecciones a cada cliente junto con la entrega de sus informes técnicos.

## Qué cambió del Autónomo 1 al Autónomo 2

| Tema | Autónomo 1 | Autónomo 2 |
|---|---|---|
| Datos | Un map global por cada dato (`nombres`, `rucs`, `telefonos`…) | Clases (`struct`) con campos privados: `Cliente`, `Tecnico`, `OrdenServicio`, `Producto`, `Inspeccion` |
| Creación | Funciones sueltas (`RegistrarCliente`) | Constructores que validan (`NuevoCliente`, `NuevoTecnico`…) |
| Modificación | Escritura directa en los maps | Setters y métodos con reglas (`SetTelefono`, `RegistrarConsumo`, `CambiarEstado`) |
| Almacenamiento | Variables globales de cada paquete | Objetos `Registro` / `Inventario` dentro de la clase `Sistema` |
| Costo del servicio | Un map de tarifas y una sola fórmula | Interfaz `Servicio` con tres implementaciones, cada una con su fórmula |
| Errores | `errors.New` con texto | Tipos de error propios (`ErrValidacion`, `ErrEstado`), errores base (`ErrNoEncontrado`, `ErrDuplicado`), envoltura con `%w`, `errors.Is` / `errors.As` y `recover` |
| Alertas | Solo de stock | Interfaz `Alertable`: productos, servicios atrasados e informes vencidos en un mismo panel |
| Fechas | Texto `"2026-11-16"` | `time.Time` |

## Alcance

**Qué hace**

- Registra, lista y modifica clientes residenciales, comerciales e industriales (RUC validado).
- Registra técnicos (cédula validada con dígito verificador), los activa o desactiva y comprueba su especialidad antes de asignarles un servicio.
- Programa órdenes de servicio con área, técnico y costo; controla su estado (programado → en curso → finalizado, o cancelado) y cotiza los tres tipos de servicio para un área.
- Lleva el inventario de productos químicos: registro sanitario único, stock mínimo, ingresos, consumos y alertas de desabastecimiento.
- Programa inspecciones, registra su resultado y la entrega del informe técnico (plazo de 5 días) y calcula los indicadores de calidad y de entrega de informes.
- Reúne en un panel todas las alertas: productos por reponer, servicios atrasados e informes pendientes o vencidos.

**Qué no hace (fuera de alcance)**

- Facturación, cobros ni contabilidad.
- Rutas, mapas ni GPS.
- Aplicación móvil.
- Base de datos: los datos viven en memoria mientras el programa corre.
- Usuarios con contraseña ni roles.

## Clases y paquetes

| Paquete | Clases (struct) | Interfaces | Responsabilidad |
|---|---|---|---|
| `comun` | `ErrValidacion`, `ErrEstado` | implementan `error` | Errores propios y validaciones compartidas (texto, RUC, cédula, teléfono, fechas) |
| `clientes` | `Cliente`, `Registro` | `Cliente` implementa `fmt.Stringer` | Datos de los clientes y su tipo |
| `tecnicos` | `Tecnico`, `Registro` | `fmt.Stringer` | Personal que ejecuta los servicios |
| `servicios` | `ControlRastreros`, `ControlVoladores`, `ControlRoedores`, `OrdenServicio`, `Registro` | **`Servicio`** (propia), `Alertable`, `fmt.Stringer` | Tipos de servicio, órdenes, estados y costos |
| `productos` | `Producto`, `Inventario` | `Alertable`, `fmt.Stringer` | Inventario de productos químicos y alertas de stock |
| `inspecciones` | `Inspeccion`, `Registro` | `Alertable`, `fmt.Stringer` | Visitas de inspección, informes técnicos e indicadores |
| `main` | `Sistema`, `App` | **`Alertable`** (propia) | Coordinación entre paquetes, menú y panel de alertas |

## Estructura del proyecto

```
controlplagas/
├── go.mod                       ← un solo módulo de Go
├── README.md
├── DISENO.md                    ← documento del Paso 1 (clases, fuentes, conclusiones)
├── main.go                      ← arranque y menú (slice de opciones)
├── menu.go                      ← clase App: lo que hace cada opción y el manejo de errores
├── sistema.go                   ← clase Sistema e interfaz Alertable
├── datos.go                     ← datos de ejemplo
├── sistema_test.go              ← pruebas automáticas (go test ./...)
├── comun/errores.go             ← tipos de error propios
├── comun/validaciones.go        ← validaciones compartidas
├── clientes/clientes.go
├── tecnicos/tecnicos.go
├── servicios/servicios.go       ← interfaz Servicio y sus 3 implementaciones
├── servicios/orden.go           ← clase OrdenServicio y máquina de estados
├── productos/productos.go
└── inspecciones/inspecciones.go
```

Los paquetes de negocio no se importan entre sí: solo importan `comun` (que no importa a nadie) y `main` los coordina. Así no hay dependencias circulares, que Go no permite.

## Menú del programa

| Grupo | Opciones |
|---|---|
| Clientes y técnicos | 1 Registrar cliente · 2 Listar clientes · 3 Modificar contacto de un cliente · 4 Registrar técnico · 5 Listar técnicos · 6 Activar / desactivar técnico |
| Servicios | 7 Programar servicio · 8 Cambiar estado de un servicio · 9 Agenda por fecha · 10 Cotizar servicio (compara los 3 tipos) |
| Inventario | 11 Registrar producto · 12 Ingresar stock · 13 Registrar consumo · 14 Inventario y alertas |
| Inspecciones e informes | 15 Programar inspección · 16 Agenda por fecha · 17 Inspecciones de un cliente · 18 Registrar resultado · 19 Registrar entrega de informe · 20 Indicadores |
| General | 21 Panel de alertas · 0 Salir |

## Cómo ejecutarlo

Requiere Go 1.22 o superior.

```
go build ./...   # compila todos los paquetes
go run .         # ejecuta el menú con datos de ejemplo
go test ./...    # ejecuta las pruebas automáticas
```

Al iniciar, el programa carga datos de ejemplo con fechas relativas al día de hoy, intenta a propósito algunas operaciones inválidas (para mostrar el manejo de errores) y muestra el panel de alertas.

## Paquetes utilizados

Solo la librería estándar de Go: `fmt`, `errors`, `strings`, `strconv`, `sort`, `time`, `math`, `bufio`, `io`, `os` y `testing`. No se usan paquetes de terceros.
