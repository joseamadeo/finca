package modelos

// UnidadesTarifa son las formas en que se calcula el monto a pagar un
// trabajo. La tabla tarifas guarda un precio por unidad y fecha, y cada
// cuenta declara en la tabla cuentas cuáles de estas acepta (ver los campos
// Paga* de db.DBCuentas): solo la cuenta 1-03-01-04 (Cosecha Uva) puede
// pagar con Fichas Tintas o Fichas Criollas.
var UnidadesTarifa = []string{
	"Horas",
	"Hileras",
	"Palos",
	"Fichas Tintas",
	"Fichas Criollas",
	"Tarea",
}

// Tarifa representa un registro de la tabla tarifas: el precio de una unidad
// de trabajo a partir de la fecha Desde. El año no se guarda: se obtiene con
// YEAR(desde) cuando hace falta. Cuenta, cuando está cargada, limita el precio
// a ese número de cuenta; vacía significa tarifa genérica válida para todas
// las cuentas de esa unidad. Si el precio cambia a mitad de año se carga una
// fila nueva con una fecha posterior y la anterior queda como histórico,
// porque la clave única es cuenta + unidad + desde + importe (a la misma
// fecha pueden convivir precios distintos, decisión del usuario).
type Tarifa struct {
	Id        int
	Desde     string
	Importe   float64
	Unidad    string
	Cuenta    string
	UsuarioUM int
}
