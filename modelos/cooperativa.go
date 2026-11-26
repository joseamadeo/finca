package modelos

// Cuenta representa una cuenta contable de la cooperativa.
type Cuenta struct {
	Numero string
	Nombre string
}

// Factura representa un comprobante de factura/pago dentro de la cooperativa.
type Factura struct {
	Id               int
	Cuenta           string
	Numero           int
	Periodo          string
	Alta             int
	Baja             int
	Importe          float64
	FechaVencimiento string
	UsuarioUM        int
	NombreCuenta     string
	ImportePago      float64 // Total acumulado de pagos registrados
	FechaPago        string  // Fecha del último pago registrado
	CantidadPagos    int     // Cantidad de pagos registrados
	Saldo            float64 // Importe de la factura menos lo pagado
}

// Pago representa un pago aplicado a un registro de la tabla electrica.
// idRegistro es el número de registro (electrica.id), no el número de factura.
type Pago struct {
	Id         int
	IdRegistro int
	Fecha      string
	Importe    float64
	UsuarioUM  int
}
