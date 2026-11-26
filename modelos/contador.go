package modelos

// PagoContador representa un pago individual aplicado a un registro de la
// tabla contador. IdRegistro guarda el id del registro y UsuarioUM el usuario
// que registró el pago (el campo tabla de pagos vale 4 para contador, según
// el diccionario tbpago).
type PagoContador struct {
	Id         int
	IdRegistro int
	Fecha      string
	Importe    float64
	UsuarioUM  int
}

// Contador representa un registro de la tabla contador (honorarios de la
// contadora). Cuenta guarda el número de cuenta que le corresponde y
// NombreCuenta es solo presentación (viene del JOIN con cuentas).
// Los pagos individuales vienen anidados en Pagos (ver ListarContadores).
type Contador struct {
	Id           int
	Cuenta       string
	NombreCuenta string
	Periodo      string
	Fecha        string
	Importe      float64
	Observacion  string
	UsuarioUM    int
	Pagos        []PagoContador
}

// ImportePago devuelve el total acumulado de pagos del registro.
func (c *Contador) ImportePago() float64 {
	var total float64
	for _, p := range c.Pagos {
		total += p.Importe
	}
	return total
}

// Saldo devuelve el importe del registro menos lo ya pagado.
func (c *Contador) Saldo() float64 {
	return c.Importe - c.ImportePago()
}

// CantidadPagos devuelve la cantidad de pagos registrados.
func (c *Contador) CantidadPagos() int {
	return len(c.Pagos)
}
