package db

import (
	"finca/modelos"
	"fmt"
	"strconv"
)

// TablaPagoTrabajos es el valor constante que identifica en pagos.tabla a
// los pagos asociados a registros de la tabla trabajos. Coincide con el id 5
// de la tabla tbpago ("trabajos").
const TablaPagoTrabajos = 5

// unidadesCuentaSQL describe, desde las columnas paga* de cuentas (alias c),
// todas las unidades de pago que la cuenta admite para la tarifa (alias tar).
// La comparten ListarTrabajos y PrecioUnitario para que ambas usen el mismo
// criterio. Antes se elegía una sola unidad con un CASE y eso hacía que, por
// ejemplo, 1-01-00-06 (Horas y Tarea) siempre tomara Horas aunque la tarifa
// vigente más reciente fuera la de Tarea.
const unidadesCuentaSQL = `(
	(c.pagaHoras = 1 AND tar.unidad = 'Horas') OR
	(c.pagaHileras = 1 AND tar.unidad = 'Hileras') OR
	(c.pagaPalos = 1 AND tar.unidad = 'Palos') OR
	(c.pagaFichasTintas = 1 AND tar.unidad = 'Fichas Tintas') OR
	(c.pagaFichasCriollas = 1 AND tar.unidad = 'Fichas Criollas') OR
	(c.pagaTarea = 1 AND tar.unidad = 'Tarea')
)`

// DBTrabajos agrupa las instrucciones SQL de la pantalla Trabajos.
type DBTrabajos struct {
	con *Conexion
}

// NewDBTrabajos usa la conexión singleton definida en conexion.go.
func NewDBTrabajos() (*DBTrabajos, error) {
	con, err := GetInstance()
	if err != nil {
		return nil, err
	}
	return &DBTrabajos{
		con: con,
	}, nil
}

// ListarTrabajos devuelve los trabajos ordenados por fecha y, dentro de la
// misma fecha, por cuenta (con el id como desempate), con el nombre de la
// cuenta (JOIN con cuentas), el nombre del obrero (JOIN con obreros), el año
// derivado de la fecha mediante YEAR(fecha), el precio unitario vigente en
// tarifas entre las unidades que admite la cuenta y con sus pagos
// individuales anidados en Trabajo.Pagos. El precio busca primero una tarifa
// de la cuenta misma (la más reciente si hay varias) y, si no hay, cae en la
// tarifa genérica (cuenta NULL) más reciente de esas unidades.
func (db *DBTrabajos) ListarTrabajos() ([]modelos.Trabajo, error) {
	query := fmt.Sprintf(`SELECT t.id, t.cuenta, t.fecha, t.idObrero, YEAR(t.fecha) AS anio,
			t.cantidad, t.importe, t.detalle, t.observacion, t.usuarioUM,
			c.nombre AS nombreCuenta, o.nombre AS nombreObrero,
			(SELECT tar.importe FROM tarifas tar
				WHERE %s
				AND (tar.cuenta = t.cuenta OR tar.cuenta IS NULL)
				AND tar.desde <= t.fecha
				ORDER BY (tar.cuenta = t.cuenta) DESC, tar.desde DESC, tar.id DESC
				LIMIT 1) AS precioUnitario
		FROM trabajos t
		LEFT JOIN cuentas c ON c.numero = t.cuenta
		LEFT JOIN obreros o ON o.id = t.idObrero
		ORDER BY t.fecha ASC, t.cuenta ASC, t.id ASC`, unidadesCuentaSQL)
	dt, err := db.con.MuestraDatosDT(query)
	if err != nil {
		return nil, err
	}

	var trabajos []modelos.Trabajo
	for _, row := range dt {
		t := modelos.Trabajo{}
		if v, ok := row["id"].(int64); ok {
			t.Id = int(v)
		}
		if v, ok := row["usuarioUM"].(int64); ok {
			t.UsuarioUM = int(v)
		}
		t.Anio = int(enteroDeFila(row["anio"]))
		t.Cuenta = textoDeFila(row["cuenta"])
		t.NombreCuenta = textoDeFila(row["nombreCuenta"])
		t.IdObrero = int(enteroDeFila(row["idObrero"]))
		t.NombreObrero = textoDeFila(row["nombreObrero"])
		t.Fecha = fechaDeFila(row["fecha"])
		t.Cantidad = importeDeFila(row["cantidad"])
		t.Importe = importeDeFila(row["importe"])
		t.PrecioUnitario = importeDeFila(row["precioUnitario"])
		t.Detalle = textoDeFila(row["detalle"])
		t.Observacion = textoDeFila(row["observacion"])
		trabajos = append(trabajos, t)
	}

	// Pagos individuales de todos los trabajos. Se leen una sola vez y se
	// anidan en cada trabajo, de modo que ImportePago(), Saldo() y
	// CantidadPagos() queden listos para la tabla y para el detalle.
	pagosQuery := fmt.Sprintf(
		"SELECT id, idRegistro, fecha, Importe, usuariUM FROM pagos WHERE tabla = %d ORDER BY fecha ASC, id ASC",
		TablaPagoTrabajos)
	dtPagos, err := db.con.MuestraDatosDT(pagosQuery)
	if err != nil {
		return nil, err
	}

	indice := make(map[int]int, len(trabajos))
	for i := range trabajos {
		indice[trabajos[i].Id] = i
	}

	for _, row := range dtPagos {
		p := modelos.PagoTrabajo{}
		if v, ok := row["id"].(int64); ok {
			p.Id = int(v)
		}
		if v, ok := row["idRegistro"].(int64); ok {
			p.IdRegistro = int(v)
		}
		if v, ok := row["usuariUM"].(int64); ok {
			p.UsuarioUM = int(v)
		}
		p.Fecha = fechaDeFila(row["fecha"])
		p.Importe = importeDeFila(row["Importe"])

		// Los pagos sin trabajo asociado se descartan.
		if i, ok := indice[p.IdRegistro]; ok {
			trabajos[i].Pagos = append(trabajos[i].Pagos, p)
		}
	}

	return trabajos, nil
}

// PrecioUnitario devuelve el precio de tarifa vigente a la fecha indicada
// (DD/MM/AAAA) entre las unidades que acepta la cuenta. Prefiere la tarifa
// cargada para esa cuenta (la más reciente si hay varias) y, si no existe,
// usa la genérica más reciente. Devuelve 0 cuando no hay ninguna tarifa
// aplicable. Usa el mismo criterio que ListarTrabajos.
func (db *DBTrabajos) PrecioUnitario(cuenta, fecha string) (float64, error) {
	cuentaEsc := escaparSQL(cuenta)
	query := fmt.Sprintf(`SELECT tar.importe
		FROM tarifas tar
		JOIN cuentas c ON c.numero = '%s'
		WHERE %s
			AND (tar.cuenta = '%s' OR tar.cuenta IS NULL)
			AND tar.desde <= '%s'
		ORDER BY (tar.cuenta = '%s') DESC, tar.desde DESC, tar.id DESC
		LIMIT 1`, cuentaEsc, unidadesCuentaSQL, cuentaEsc, fechaADB(fecha), cuentaEsc)

	dt, err := db.con.MuestraDatosDT(query)
	if err != nil {
		return 0, err
	}
	if len(dt) == 0 {
		return 0, nil
	}
	return importeDeFila(dt[0]["importe"]), nil
}

// AgregarTrabajo inserta un trabajo en la tabla trabajos y devuelve su id
// generado. La columna anio no existe: el año sale de YEAR(fecha).
//
// IdObrero llega como 0 cuando el trabajo no tiene obrero asignado y en ese
// caso se escribe NULL (la columna es anulable a propósito).
func (db *DBTrabajos) AgregarTrabajo(t modelos.Trabajo) (int, error) {
	idObrero := "NULL"
	if t.IdObrero > 0 {
		idObrero = strconv.Itoa(t.IdObrero)
	}

	sq := fmt.Sprintf(
		"INSERT INTO trabajos (cuenta, fecha, idObrero, cantidad, importe, detalle, observacion, usuarioUM) VALUES ('%s', '%s', %s, %f, %f, '%s', '%s', %d)",
		escaparSQL(t.Cuenta), fechaADB(t.Fecha), idObrero, t.Cantidad, t.Importe,
		escaparSQL(t.Detalle), escaparSQL(t.Observacion), t.UsuarioUM,
	)
	id, err := db.con.TransaccionID(sq)
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

// AgregarPagoTrabajo inserta un pago en la tabla pagos. El campo tabla
// siempre toma el valor constante TablaPagoTrabajos y idRegistro el id del
// trabajo.
func (db *DBTrabajos) AgregarPagoTrabajo(p modelos.PagoTrabajo) error {
	sq := fmt.Sprintf(
		"INSERT INTO pagos (tabla, idRegistro, fecha, Importe, usuariUM) VALUES (%d, %d, '%s', %f, %d)",
		TablaPagoTrabajos, p.IdRegistro, fechaADB(p.Fecha), p.Importe, p.UsuarioUM,
	)
	return db.con.Transaccion(sq)
}
