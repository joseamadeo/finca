package modelos

// PagoTrabajo representa un pago individual aplicado a un trabajo.
//
// Es el mismo registro que PagoGasto: lo único que cambia es la tabla a la
// que apunta (pagos.tabla = 5, "trabajos") y que idRegistro guarda el id de
// la tabla trabajos. Se declara como alias para no duplicar la estructura.
type PagoTrabajo = PagoGasto

// Trabajo representa un trabajo realizado por la finca (poda, atada, cortar
// cañota, desorrilla, limpieza de acequia, cambio de palos).
//
// El año NO es una columna: se obtiene de la fecha con YEAR(fecha) en las
// consultas (ver db.DBTrabajos.ListarTrabajos) y se guarda solo en Anio
// como valor leído, nunca se persiste.
type Trabajo struct {
	Id           int
	Cuenta       string
	NombreCuenta string
	Fecha        string // DD/MM/AAAA
	Anio         int    // YEAR(fecha), calculado en la consulta
	// IdObrero relaciona el trabajo con el padrón de obreros (obreros.id).
	// 0 significa "sin obrero" y se guarda como NULL en la tabla, porque no
	// todo trabajo tiene una persona asignada (ej. trabajos con tractor).
	IdObrero     int
	NombreObrero string // nombre del obrero, traído con JOIN en la consulta
	Cantidad     float64
	Importe      float64
	// PrecioUnitario es el precio de tarifa vigente a la fecha del trabajo
	// entre las unidades que acepta la cuenta: primero la tarifa cargada para
	// esa cuenta (la más reciente si hay varias) y luego la genérica. No se
	// persiste: se calcula en ListarTrabajos (ver db/trabajos.go).
	PrecioUnitario float64
	Detalle        string // desglose por cuartel / unidad
	Observacion    string
	UsuarioUM      int
	Pagos          []PagoTrabajo
}

// ImportePago devuelve el total acumulado de pagos del trabajo.
func (t *Trabajo) ImportePago() float64 {
	var total float64
	for _, p := range t.Pagos {
		total += p.Importe
	}
	return total
}

// Saldo devuelve el importe del trabajo menos lo ya pagado.
func (t *Trabajo) Saldo() float64 {
	return t.Importe - t.ImportePago()
}

// CantidadPagos devuelve la cantidad de pagos registrados.
func (t *Trabajo) CantidadPagos() int {
	return len(t.Pagos)
}
