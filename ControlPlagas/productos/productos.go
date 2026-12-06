// Package productos define la clase Producto (productos químicos: insecticidas,
// rodenticidas, cebos) y el Inventario que los guarda.
//
// Cada producto tiene un stock mínimo: cuando el stock llega a ese nivel o
// baja de él, el sistema alerta un próximo desabastecimiento.
package productos

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"controlplagas/comun"
)

// Niveles de stock que muestra el sistema.
const (
	NivelNormal  = "normal"
	NivelReponer = "REPONER"
	NivelAgotado = "AGOTADO"
)

var unidadesValidas = [3]string{"litros", "kg", "unidades"}

// Producto es la clase que representa un producto químico del inventario.
//
// Encapsulación: el stock es privado y NO tiene setter. La única forma de
// cambiarlo es con IngresarStock (compras) y RegistrarConsumo (uso en un
// servicio), que validan la cantidad. Así el stock nunca puede quedar
// negativo ni cambiar sin dejar una razón.
type Producto struct {
	id                int
	nombre            string
	registroSanitario string
	unidad            string
	stock             float64
	stockMinimo       float64
}

// NuevoProducto valida los datos y crea un producto con su stock inicial.
// Ningún producto entra al inventario sin registro sanitario, porque la
// empresa solo puede aplicar plaguicidas registrados ante la autoridad.
func NuevoProducto(nombre, registroSanitario, unidad string, stockInicial, stockMinimo float64) (*Producto, error) {
	p := &Producto{}
	var err error
	if p.nombre, err = comun.Texto("nombre", nombre, 80); err != nil {
		return nil, err
	}
	if p.registroSanitario, err = comun.Texto("registro sanitario", registroSanitario, 30); err != nil {
		return nil, err
	}
	p.registroSanitario = strings.ToUpper(p.registroSanitario)
	if p.unidad, err = comun.Opcion("unidad", unidad, unidadesValidas[:]); err != nil {
		return nil, err
	}
	if err = comun.NoNegativo("stock inicial", stockInicial); err != nil {
		return nil, err
	}
	if err = p.SetStockMinimo(stockMinimo); err != nil {
		return nil, err
	}
	p.stock = stockInicial
	return p, nil
}

// Getters.
func (p *Producto) ID() int                   { return p.id }
func (p *Producto) Nombre() string            { return p.nombre }
func (p *Producto) RegistroSanitario() string { return p.registroSanitario }
func (p *Producto) Unidad() string            { return p.unidad }
func (p *Producto) Stock() float64            { return p.stock }
func (p *Producto) StockMinimo() float64      { return p.stockMinimo }

// SetStockMinimo cambia el nivel de alerta del producto.
func (p *Producto) SetStockMinimo(minimo float64) error {
	if err := comun.NoNegativo("stock mínimo", minimo); err != nil {
		return err
	}
	p.stockMinimo = minimo
	return nil
}

// IngresarStock suma una compra o reposición y devuelve el stock resultante.
func (p *Producto) IngresarStock(cantidad float64) (float64, error) {
	if err := comun.Positivo("cantidad", cantidad); err != nil {
		return p.stock, err
	}
	p.stock += cantidad
	return p.stock, nil
}

// RegistrarConsumo descuenta lo usado en un servicio y devuelve el stock que
// queda. Si no alcanza, no descuenta nada y devuelve un error con el detalle.
func (p *Producto) RegistrarConsumo(cantidad float64) (float64, error) {
	if err := comun.Positivo("cantidad", cantidad); err != nil {
		return p.stock, err
	}
	if cantidad > p.stock {
		return p.stock, comun.Validacion("cantidad", fmt.Sprintf(
			"stock insuficiente de %s: hay %.2f %s y se piden %.2f", p.nombre, p.stock, p.unidad, cantidad))
	}
	p.stock -= cantidad
	return p.stock, nil
}

// Nivel clasifica el stock: AGOTADO, REPONER (en el mínimo o por debajo) o normal.
func (p *Producto) Nivel() string {
	switch {
	case p.stock == 0:
		return NivelAgotado
	case p.stock <= p.stockMinimo:
		return NivelReponer
	default:
		return NivelNormal
	}
}

// NecesitaReposicion indica si el stock está en su mínimo o por debajo.
func (p *Producto) NecesitaReposicion() bool {
	return p.Nivel() != NivelNormal
}

// Alerta avisa un próximo desabastecimiento. Con este método Producto cumple
// la interfaz Alertable definida en main. El parámetro hoy no se usa aquí,
// pero es parte de la firma común a todas las clases que generan alertas.
func (p *Producto) Alerta(hoy time.Time) (string, bool) {
	if !p.NecesitaReposicion() {
		return "", false
	}
	return fmt.Sprintf("Producto %s: %s (stock %.2f %s, mínimo %.2f)",
		p.nombre, p.Nivel(), p.stock, p.unidad, p.stockMinimo), true
}

// String implementa fmt.Stringer.
func (p *Producto) String() string {
	return fmt.Sprintf("#%d %s | reg. %s | stock %.2f %s | mínimo %.2f %s | %s",
		p.id, p.nombre, p.registroSanitario, p.stock, p.unidad, p.stockMinimo, p.unidad, p.Nivel())
}

// ---------- Inventario ----------

// Inventario guarda los productos. Usa dos estructuras de datos:
//   - productos: map por ID, para buscar un producto directamente;
//   - porRegistro: map por registro sanitario, para detectar duplicados sin
//     recorrer todo el inventario (en el Autónomo 1 se recorría con un for).
type Inventario struct {
	productos   map[int]*Producto
	porRegistro map[string]int
	siguienteID int
}

// NuevoInventario crea un inventario vacío.
func NuevoInventario() *Inventario {
	return &Inventario{
		productos:   make(map[int]*Producto),
		porRegistro: make(map[string]int),
		siguienteID: 1,
	}
}

// Agregar asigna un ID al producto y lo guarda. Si el registro sanitario ya
// existe, el error indica que se use "ingresar stock" en lugar de duplicarlo.
func (inv *Inventario) Agregar(p *Producto) (int, error) {
	if p == nil {
		return 0, comun.Validacion("producto", "no se puede agregar un producto vacío")
	}
	if id, ok := inv.porRegistro[p.registroSanitario]; ok {
		return 0, fmt.Errorf("%w: use la opción de ingresar stock",
			comun.Duplicado("producto", "registro", p.registroSanitario, id))
	}
	p.id = inv.siguienteID
	inv.siguienteID++
	inv.productos[p.id] = p
	inv.porRegistro[p.registroSanitario] = p.id
	return p.id, nil
}

// Buscar devuelve el producto con ese ID.
func (inv *Inventario) Buscar(id int) (*Producto, error) {
	p, ok := inv.productos[id]
	if !ok {
		return nil, comun.NoEncontrado("producto", id)
	}
	return p, nil
}

// Listar devuelve todos los productos ordenados por ID.
func (inv *Inventario) Listar() []*Producto {
	return inv.listar(func(*Producto) bool { return true })
}

// BajoMinimo devuelve los productos que hay que reponer.
func (inv *Inventario) BajoMinimo() []*Producto {
	return inv.listar((*Producto).NecesitaReposicion)
}

// listar recibe la condición como función. En BajoMinimo se le pasa la
// "expresión de método" (*Producto).NecesitaReposicion, que es una función
// que recibe un *Producto y devuelve bool: justo lo que pide incluir.
func (inv *Inventario) listar(incluir func(*Producto) bool) []*Producto {
	lista := make([]*Producto, 0, len(inv.productos))
	for _, p := range inv.productos {
		if incluir(p) {
			lista = append(lista, p)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}
