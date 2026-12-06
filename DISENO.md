# PlagaControl · Aprendizaje Autónomo 2

## Paso 1: Continuación del plan — clases del sistema y fundamentos del diseño

**Estudiante:** Angel Gabriel Jara Elizalde · **Asignatura:** Programación Orientada a Objetos (Go) · UIDE · **Facilitador:** Carlos Arévalo

---

## 1. Punto de partida

En el Aprendizaje Autónomo 1 se planificó el sistema y se programó una primera versión con los temas de la Unidad 1 (funciones y paquetes) y de la Unidad 2, Tema 1 (arrays, slices y maps). Esa versión ya funcionaba, pero guardaba cada dato en su propio map global: un cliente era, en realidad, cinco entradas en cinco maps distintos (`nombres[id]`, `rucs[id]`, `telefonos[id]`…). Nada impedía que una parte del código cambiara un dato sin validarlo, y el costo de los tres servicios salía de una sola fórmula, aunque en la práctica cada servicio se cobra distinto.

El propio código del Autónomo 1 dejó anotado el siguiente paso: reemplazar los maps por un struct `Cliente` con sus métodos, y convertir cada tipo de servicio en un struct que implemente una interfaz `Servicio`. Este documento cumple ese plan con los temas de la Unidad 2, Tema 2 (structs, métodos y constructores) y de la Unidad 3 (encapsulación, setters, manejo de errores e interfaces).

## 2. Clases identificadas y su relación con las funcionalidades del Autónomo 1

En Go no existe la palabra `class`: una clase se construye con un `struct` (los atributos) y los métodos asociados a ese struct (el comportamiento). En adelante se usa "clase" en ese sentido.

| Clase (struct) | Atributos (todos privados) | Constructor | Métodos principales | Funcionalidad del Autónomo 1 que cubre | Opciones del menú |
|---|---|---|---|---|---|
| `Cliente` | id, nombre, ruc, telefono, direccion, tipo | `NuevoCliente` | `ID`, `Nombre`, `RUC`… (getters), `SetTelefono`, `SetDireccion`, `String` | `RegistrarCliente`, `ConsultarCliente`, `ActualizarTelefono` | 1, 2, 3 |
| `Tecnico` | id, nombre, cedula, especialidad, activo | `NuevoTecnico` | getters, `SetEspecialidad`, `Activar`, `Desactivar`, `PuedeAtender`, `String` | `RegistrarTecnico`, `EstaActivo`, `CambiarEstado` | 4, 5, 6 |
| `ControlRastreros`, `ControlVoladores`, `ControlRoedores` | tarifaBase (incrustada) + reglas propias | valores del catálogo | `Codigo`, `Nombre`, `Descripcion`, `CalcularCosto` | `CalcularCosto`, `TiposDisponibles` (antes un map de tarifas) | 7, 10 |
| `OrdenServicio` | id, idCliente, idTecnico, servicio, fecha, areaM2, estado | `NuevaOrden` | getters, `AsignarTecnico`, `CambiarEstado`, `EstadosSiguientes`, `Costo`, `Alerta`, `String` | `ProgramarServicio`, `AsignarTecnico`, `CambiarEstadoServicio`, `ListarPorFecha` | 7, 8, 9 |
| `Producto` | id, nombre, registroSanitario, unidad, stock, stockMinimo | `NuevoProducto` | getters, `SetStockMinimo`, `IngresarStock`, `RegistrarConsumo`, `Nivel`, `NecesitaReposicion`, `Alerta`, `String` | `RegistrarProducto`, `IngresarStock`, `RegistrarConsumo`, `NecesitaReposicion` | 11–14 |
| `Inspeccion` | id, idCliente, fechaVisita, estado, hallazgos, conforme, fechaInforme | `NuevaInspeccion` | getters, `RegistrarResultado`, `RegistrarEntregaInforme`, `FechaLimite`, `InformeATiempo`, `Alerta`, `String` | `ProgramarInspeccion`, `RegistrarResultado`, `RegistrarEntregaInforme` | 15–19 |
| `Registro` (uno por paquete) e `Inventario` | map por ID, siguienteID (e índice por registro sanitario en `Inventario`) | `NuevoRegistro`, `NuevoInventario` | `Agregar`, `Buscar`, `Listar…`, indicadores | Los maps globales y las funciones de listado | todas |
| `Sistema` | los cinco registros y el reloj del sistema | `NuevoSistema` | `ProgramarServicio`, `CambiarEstadoServicio`, `ProgramarInspeccion`, `Alertas` | Las funciones de coordinación de `datos.go` | 7, 8, 15, 21 |
| `App` | el sistema y la entrada del teclado | `NuevaApp` | una por cada opción del menú, `leer`, `leerNumero`, `leerEntero` | Las funciones de `menu.go` | todas |
| `ErrValidacion`, `ErrEstado` | Campo y Motivo / Entidad, ID, Actual y Pedido | `comun.Validacion` | `Error` | Los `errors.New` con texto | todas |

**Interfaces del sistema**

| Interfaz | Métodos | Quién la implementa | Para qué |
|---|---|---|---|
| `Servicio` (propia, paquete `servicios`) | `Codigo`, `Nombre`, `Descripcion`, `CalcularCosto` | `ControlRastreros`, `ControlVoladores`, `ControlRoedores` | Que cada tipo calcule su costo con su propia regla y que la orden y el menú lo usen sin saber de qué tipo es |
| `Alertable` (propia, paquete `main`) | `Alerta(hoy)` | `Producto`, `OrdenServicio`, `Inspeccion` | Juntar en un solo panel alertas de tres clases distintas |
| `error` (librería estándar) | `Error` | `ErrValidacion`, `ErrEstado` | Errores con datos que el menú puede consultar |
| `fmt.Stringer` (librería estándar) | `String` | todas las clases de negocio | Mostrar cada objeto con `fmt.Println` y una sola función `imprimir` |
| `io.Reader` (librería estándar) | `Read` | `os.Stdin` | Que la `App` lea del teclado o de cualquier otra fuente |

### 2.1 Diagrama de clases

```mermaid
classDiagram
    class Servicio {
        <<interface>>
        +Codigo() string
        +Nombre() string
        +Descripcion() string
        +CalcularCosto(areaM2) float64
    }
    class Alertable {
        <<interface>>
        +Alerta(hoy) bool
    }
    class tarifaBase {
        -codigo string
        -nombre string
        -tarifaM2 float64
    }
    class ControlRastreros {
        -umbralDescuento float64
        -descuento float64
    }
    class ControlVoladores {
        -cargoNebulizacion float64
    }
    class ControlRoedores {
        -m2PorEstacion float64
        -precioEstacion float64
        +Estaciones(areaM2) int
    }
    class OrdenServicio {
        -id int
        -idCliente int
        -idTecnico int
        -servicio Servicio
        -fecha Time
        -areaM2 float64
        -estado string
        +AsignarTecnico(id) error
        +CambiarEstado(estado, hoy) error
        +Costo() float64
    }
    class Cliente {
        -id int
        -nombre string
        -ruc string
        -telefono string
        -direccion string
        -tipo string
        +SetTelefono(t) error
        +SetDireccion(d) error
    }
    class Tecnico {
        -id int
        -nombre string
        -cedula string
        -especialidad string
        -activo bool
        +Activar()
        +Desactivar()
        +PuedeAtender(codigo) error
    }
    class Producto {
        -stock float64
        -stockMinimo float64
        +IngresarStock(c) float64
        +RegistrarConsumo(c) float64
    }
    class Inspeccion {
        -fechaVisita Time
        -estado string
        -conforme bool
        -fechaInforme Time
        +RegistrarResultado(h, conforme, hoy) error
        +RegistrarEntregaInforme(fecha, hoy) error
    }
    class Sistema {
        +ProgramarServicio() OrdenServicio
        +CambiarEstadoServicio(id, estado) error
        +ProgramarInspeccion() Inspeccion
        +Alertas() List~string~
    }

    ControlRastreros *-- tarifaBase : incrusta
    ControlVoladores *-- tarifaBase : incrusta
    ControlRoedores *-- tarifaBase : incrusta
    Servicio <|.. ControlRastreros
    Servicio <|.. ControlVoladores
    Servicio <|.. ControlRoedores
    OrdenServicio --> Servicio : usa
    Alertable <|.. Producto
    Alertable <|.. OrdenServicio
    Alertable <|.. Inspeccion
    Sistema *-- Cliente : registro de clientes
    Sistema *-- Tecnico : registro de técnicos
    Sistema *-- OrdenServicio : registro de órdenes
    Sistema *-- Producto : inventario
    Sistema *-- Inspeccion : registro de inspecciones
```

### 2.2 Uso de las clases

**Crear un objeto válido o recibir el motivo del error.** El constructor es la única forma de crear un cliente; si un dato no sirve, no se crea nada:

```go
c, err := clientes.NuevoCliente("Panadería El Trigal", "1790012345001",
    "022456789", "Av. América N34-12", "comercial")
if err != nil {
    mostrarError(err) // ✗ Revise el dato «RUC»: debe tener 13 dígitos
    return
}
id, err := sis.clientes.Agregar(c) // asigna el ID y rechaza RUC repetidos
```

**Modificar solo con reglas.** No existe `c.telefono = "..."` desde fuera del paquete; el setter valida y, si falla, el cliente conserva el dato anterior:

```go
if err := c.SetTelefono("02-555"); err != nil { ... } // rechazado, el teléfono no cambia
```

**Polimorfismo con la interfaz `Servicio`.** El mismo `for` obtiene tres costos distintos, porque cada tipo aplica su propia fórmula:

```go
for _, s := range servicios.Catalogo() {
    costo, _ := s.CalcularCosto(1200)
    fmt.Println(s.Nombre(), costo)
}
// control de rastreros           904.00  (500 m² a 0,80 + 700 m² con 10 % de descuento)
// control de insectos voladores  850.00  (1200 × 0,70 + 10 de nebulización)
// control de roedores            648.00  (1200 × 0,50 + 12 estaciones × 4)
```

**Polimorfismo con la interfaz `Alertable`.** Un producto, una orden y una inspección responden a la misma pregunta con reglas diferentes:

```go
var fuentes []Alertable // producto, orden de servicio, inspección...
for _, f := range fuentes {
    if mensaje, hay := f.Alerta(hoy); hay {
        fmt.Println("⚠", mensaje)
    }
}
```

**Reconocer el tipo de error aunque venga envuelto.** `Sistema` agrega contexto con `%w` y el menú sigue sabiendo cuál fue la causa:

```go
_, err := sis.ProgramarServicio(99, "rastreros", "2026-12-01", 100, 1)
// err: "no se programó el servicio: cliente #99 no encontrado"
errors.Is(err, comun.ErrNoEncontrado) // true
```

## 3. Fundamentos del diseño: qué dicen las fuentes y cómo se aplicaron

### 3.1 ¿Se puede programar orientado a objetos en Go?

La respuesta oficial del equipo de Go es "sí y no": el lenguaje tiene tipos y métodos y permite un estilo orientado a objetos, pero no tiene jerarquía de tipos ni herencia (The Go Authors, s. f.-a). En lugar de herencia ofrece la incrustación de un struct dentro de otro y las interfaces. Esto coincide con un principio clásico del diseño orientado a objetos, preferir la composición sobre la herencia de clases (Gamma et al., 1994).

**Cómo se aplicó.** Los tres tipos de servicio comparten código y tarifa por m² porque incrustan el struct `tarifaBase`; cada uno añade su propia regla de costo. El `Sistema` *tiene* registros, no *es* un registro.

**Lo que no resuelve la fuente.** La incrustación parece herencia, pero no lo es: un `ControlRastreros` no se puede usar donde se espera una `tarifaBase`. Si solo se hubiera usado incrustación, no habría polimorfismo. Por eso el polimorfismo del sistema viene **siempre de las interfaces** (`Servicio`, `Alertable`), y la incrustación se usa únicamente para no repetir código. Separar esos dos papeles fue una decisión consciente, no algo que Go imponga.

### 3.2 Encapsulación: privacidad por paquete, no por clase

En Go un identificador es visible fuera de su paquete solo si empieza con mayúscula (The Go Authors, 2024). Por eso todos los atributos de las clases están en minúscula y se exponen con getters.

**Crítica a la fuente aplicada al proyecto.** En Java o C#, `private` protege el atributo incluso de otras clases del mismo archivo. En Go la frontera es el **paquete**: cualquier función dentro de `clientes` puede escribir `c.ruc` directamente. La encapsulación es, entonces, más débil de lo que parece. La posición adoptada es compensarlo con la organización: **cada paquete contiene una sola clase de negocio y su registro**, de modo que la frontera del paquete coincide casi con la de la clase, y dentro del paquete las modificaciones pasan también por los setters (por ejemplo, `NuevoCliente` usa `SetTelefono` para no duplicar la regla).

### 3.3 Getters y setters: solo donde el negocio lo permite

*Effective Go* recomienda no anteponer `Get` a los getters (`Nombre()`, no `GetNombre()`) y llamar a los setters `SetX` (The Go Authors, s. f.-b). Se siguió esa convención.

**Lo que se cuestionó.** Escribir un getter y un setter por atributo, sin más, produce objetos que solo guardan datos y no protegen nada. Por eso:

- No existen `SetRUC`, `SetCedula` ni `SetTipo`: identifican al registro y no deben cambiar.
- `Producto` no tiene `SetStock`. El stock solo cambia con `IngresarStock` y `RegistrarConsumo`, que validan la cantidad y nunca dejan el stock en negativo.
- `Inspeccion` no tiene setters de estado: su ciclo (programada → realizada → informe entregado) solo avanza con sus métodos, en orden.

La encapsulación, más que esconder atributos, consiste en que **el objeto no pueda quedar en un estado inválido**.

### 3.4 Interfaces pequeñas y definidas por quien las usa

Un proverbio de la comunidad de Go sostiene que cuanto más grande es una interfaz, más débil es la abstracción (Pike, 2015a), y *Effective Go* observa que en Go son comunes las interfaces de uno o dos métodos (The Go Authors, s. f.-b).

**Cómo se aplicó.** `Alertable` tiene un solo método y está definida en `main`, que es quien la usa. `Producto`, `OrdenServicio` e `Inspeccion` la cumplen sin importar `main` ni conocerla, porque en Go la implementación es implícita.

**Dónde el proyecto se aparta de la recomendación, y por qué.** `Servicio` tiene cuatro métodos. Una versión mínima tendría solo `CalcularCosto`, pero el menú necesita mostrar el nombre, el código y la fórmula de cada tipo; separarlo en dos interfaces habría añadido complejidad sin un beneficio real en un sistema de este tamaño. Es un equilibrio deliberado entre la regla general y la necesidad concreta.

### 3.5 Errores como valores

En Go los errores no son excepciones: son valores que la función devuelve y que quien la llama debe revisar (Gerrand, 2011; Pike, 2015b). Desde Go 1.13 un error puede envolver a otro con `%w` y revisarse con `errors.Is` (¿es este error?) y `errors.As` (¿es de este tipo?) (Neil y Amsterdam, 2019).

**Cómo se aplicó.**

- Errores base comunes (`ErrNoEncontrado`, `ErrDuplicado`) que cada paquete envuelve con su contexto.
- Tipos de error propios con datos: `ErrValidacion` dice **qué campo** falló y `ErrEstado` **en qué estado** estaba el registro. Con `errors.As` el menú lee esos campos y da un mensaje preciso.
- `Sistema` envuelve los errores ("no se programó el servicio: …") sin ocultar la causa.
- `panic` queda reservado para errores de programación. *Effective Go* aconseja evitarlo si el problema se puede manejar (The Go Authors, s. f.-b). Aun así, `ejecutarSeguro` usa `recover` como red de seguridad, porque un cierre inesperado borraría todos los datos en memoria.

**El punto de vista contrario.** La crítica más persistente a Go es justamente la extensión de este manejo: el `if err != nil` se repite muchas veces. El propio equipo de Go reconoce que es una de las quejas más antiguas, y en junio de 2025 anunció que dejará de buscar una sintaxis especial para resolverla, después de varias propuestas sin consenso (Griesemer, 2025). En este proyecto la repetición se aceptó a cambio de una ventaja concreta: cada error lleva el contexto exacto de dónde ocurrió, y en un sistema donde un dato mal digitado (una cédula o un RUC) es el error más frecuente, ese contexto es lo que el usuario necesita para corregirlo.

### 3.6 Estructuras de datos

- **map por ID** en cada registro: buscar por ID es la operación más frecuente y el map la resuelve sin recorrer todos los elementos.
- **Índice secundario** (`porRegistro` en `Inventario`): un segundo map por registro sanitario detecta duplicados sin recorrer el inventario, como se hacía en el Autónomo 1.
- **slice ordenado** para los listados: la especificación de Go no garantiza el orden al recorrer un map (The Go Authors, 2024), así que cada listado se copia a un slice y se ordena por ID.
- **array** para lo que no cambia de tamaño: el catálogo de tres servicios y las listas de tipos válidos. `Catalogo()` devuelve una copia, para que nadie modifique el array original.
- **slice de opciones** para el menú y un **map de clave → acción** para ejecutarlas: agregar una opción es agregar una línea.

## 4. Posición adoptada y sus límites

**Posición.** En Go, la orientación a objetos se logra mejor combinando tres herramientas con papeles separados: **structs con campos privados y métodos con reglas** (encapsulación), **interfaces pequeñas** (polimorfismo) e **incrustación** (reutilizar código), en lugar de intentar imitar la herencia de Java. Los errores tratados como valores, con tipos propios, son parte del diseño de cada clase, no un añadido posterior.

**Límites reconocidos** (lo que esta versión todavía no resuelve):

1. **Datos en memoria.** Al cerrar el programa se pierde todo. La serialización (Unidad 4) permitiría guardar en archivos JSON.
2. **No es seguro para uso concurrente.** Los maps de Go no están protegidos para acceso simultáneo (The Go Authors, s. f.-a). Hoy no importa porque hay un solo usuario en consola; si el sistema pasa a ser un servicio web (Unidad 4), habrá que protegerlos (por ejemplo con `sync.Mutex`).
3. **Validación del RUC parcial.** Se comprueban longitud, provincia y el sufijo 001, pero no el dígito verificador, porque el SRI usa algoritmos distintos según el tipo de contribuyente. La cédula sí se valida con su dígito verificador.
4. **Tarifas fijas en el código.** Cambiar un precio exige recompilar. En una versión con archivo de configuración, el catálogo se cargaría al iniciar.
5. **Privacidad por paquete.** Como se explicó en 3.2, depende de la disciplina de mantener una clase por paquete.

## 5. Conclusiones y logros

Ordenados por su importancia para el sistema:

1. **Ningún objeto puede quedar en un estado inválido.** Es el logro principal de la encapsulación: constructores que validan, setters solo donde el negocio lo permite y operaciones con reglas (stock, estados, plazos). La consecuencia práctica es que los indicadores de calidad y de informes se calculan sobre datos que no pueden contradecirse.
2. **El costo depende del tipo de servicio, sin condicionales.** La interfaz `Servicio` reemplazó al map de tarifas, y agregar un cuarto servicio (por ejemplo, control de termitas) solo requiere un struct nuevo con su `CalcularCosto`, sin tocar `OrdenServicio` ni el menú.
3. **Los errores informan al usuario qué corregir.** Gracias a `ErrValidacion`, `ErrEstado` y `errors.As`, el usuario ve el campo exacto que falló en lugar de un mensaje genérico, y un error inesperado ya no cierra el programa.
4. **Un solo panel reúne las alertas de tres áreas.** `Alertable` muestra el valor del polimorfismo más allá de un ejercicio: el supervisor ve en un lugar los productos por reponer, los servicios atrasados y los informes vencidos.
5. **Las reglas se pueden probar.** Como las clases reciben la fecha de hoy como parámetro, las pruebas automáticas (`go test ./...`) verifican costos, estados, plazos y errores con fechas fijas.

**Implicaciones para la siguiente etapa.** Los límites 1 y 2 coinciden con los temas de la Unidad 4 (serialización, servicios web y concurrencia). Como el estado ya está dentro de objetos y no en variables globales, esa siguiente etapa podrá agregar persistencia y acceso concurrente modificando los `Registro`, sin rehacer las clases de negocio.

## 6. Referencias

- Gamma, E., Helm, R., Johnson, R. y Vlissides, J. (1994). *Design patterns: Elements of reusable object-oriented software*. Addison-Wesley.
- Gerrand, A. (2011, 12 de julio). *Error handling and Go*. The Go Blog. https://go.dev/blog/error-handling-and-go
- Griesemer, R. (2025, 3 de junio). *[ On | No ] syntactic support for error handling*. The Go Blog. https://go.dev/blog/error-syntax
- Neil, D. y Amsterdam, J. (2019, 17 de octubre). *Working with errors in Go 1.13*. The Go Blog. https://go.dev/blog/go1.13-errors
- Pike, R. (2015a). *Go proverbs* [Charla, Gopherfest]. https://go-proverbs.github.io/
- Pike, R. (2015b, 12 de enero). *Errors are values*. The Go Blog. https://go.dev/blog/errors-are-values
- The Go Authors. (s. f.-a). *Frequently asked questions (FAQ)*. https://go.dev/doc/faq
- The Go Authors. (s. f.-b). *Effective Go*. https://go.dev/doc/effective_go
- The Go Authors. (2024). *The Go programming language specification*. https://go.dev/ref/spec
