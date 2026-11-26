package modelos

// PagoGasto representa un pago individual aplicado a un gasto.
// IdRegistro guarda el id del gasto en la tabla gastos y UsuarioUM el usuario
// que registró el pago (el campo tabla de pagos vale 2 para gastos varios).
type PagoGasto struct {
	Id         int
	IdRegistro int
	Fecha      string
	Importe    float64
	UsuarioUM  int
}

// Gasto representa un gasto varios de la finca.
type Gasto struct {
	Id           int
	Cuenta       string
	NombreCuenta string
	Fecha        string
	Cantidad     float64
	Importe      float64
	Trabajo      string
	Observacion  string
	UsuarioUM    int
	Pagos        []PagoGasto
}

// ImportePago devuelve el total acumulado de pagos del gasto.
func (g *Gasto) ImportePago() float64 {
	var total float64
	for _, p := range g.Pagos {
		total += p.Importe
	}
	return total
}

// Saldo devuelve el importe del gasto menos lo ya pagado.
func (g *Gasto) Saldo() float64 {
	return g.Importe - g.ImportePago()
}

// CantidadPagos devuelve la cantidad de pagos registrados.
func (g *Gasto) CantidadPagos() int {
	return len(g.Pagos)
}
