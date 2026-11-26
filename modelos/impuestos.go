package modelos

// PagoImpuesto representa un pago individual aplicado a un impuesto.
// IdRegistro guarda el id del impuesto en la tabla impuestos y UsuarioUM el
// usuario que registró el pago (el campo tabla de pagos vale 3 para
// impuestos, según el diccionario tbpago).
type PagoImpuesto struct {
	Id         int
	IdRegistro int
	Fecha      string
	Importe    float64
	UsuarioUM  int
}

// Impuesto representa un impuesto registrado en la tabla impuestos.
// Cuenta guarda el número de cuenta del rango 1-50-% que le corresponde y
// NombreCuenta es solo presentación (viene del JOIN con cuentas).
// Los pagos individuales vienen anidados en Pagos (ver ListarImpuestos).
type Impuesto struct {
	Id           int
	Cuenta       string
	NombreCuenta string
	Periodo      string
	Fecha        string
	Importe      float64
	Observacion  string
	UsuarioUM    int
	Pagos        []PagoImpuesto
}

// ImportePago devuelve el total acumulado de pagos del impuesto.
func (i *Impuesto) ImportePago() float64 {
	var total float64
	for _, p := range i.Pagos {
		total += p.Importe
	}
	return total
}

// Saldo devuelve el importe del impuesto menos lo ya pagado.
func (i *Impuesto) Saldo() float64 {
	return i.Importe - i.ImportePago()
}

// CantidadPagos devuelve la cantidad de pagos registrados.
func (i *Impuesto) CantidadPagos() int {
	return len(i.Pagos)
}
