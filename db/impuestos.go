package db

import (
	"finca/modelos"
	"fmt"
)

// TablaPagoImpuestos es el valor constante que identifica en pagos.tabla a
// los pagos asociados a registros de la tabla impuestos. Coincide con el id 3
// de la tabla tbpago ("impuestos").
const TablaPagoImpuestos = 3

// DBImpuestos agrupa las instrucciones SQL de la pantalla Impuestos.
type DBImpuestos struct {
	con *Conexion
}

// NewDBImpuestos usa la conexión singleton definida en conexion.go.
func NewDBImpuestos() (*DBImpuestos, error) {
	con, err := GetInstance()
	if err != nil {
		return nil, err
	}
	return &DBImpuestos{
		con: con,
	}, nil
}

// ListarImpuestos devuelve los impuestos ordenados por fecha y, dentro de la
// misma fecha, por cuenta (con el id como desempate), con el nombre de la
// cuenta (LEFT JOIN con cuentas) y con sus pagos individuales anidados en
// Impuesto.Pagos.
func (db *DBImpuestos) ListarImpuestos() ([]modelos.Impuesto, error) {
	query := `SELECT i.id, i.cuenta, i.periodo, i.fecha, i.importe,
			i.observacion, i.usuarioUM, c.nombre AS nombreCuenta
		FROM impuestos i
		LEFT JOIN cuentas c ON c.numero = i.cuenta
		ORDER BY i.fecha ASC, i.cuenta ASC, i.id ASC`
	dt, err := db.con.MuestraDatosDT(query)
	if err != nil {
		return nil, err
	}

	var impuestos []modelos.Impuesto
	for _, row := range dt {
		imp := modelos.Impuesto{}
		if v, ok := row["id"].(int64); ok {
			imp.Id = int(v)
		}
		if v, ok := row["usuarioUM"].(int64); ok {
			imp.UsuarioUM = int(v)
		}
		imp.Cuenta = textoDeFila(row["cuenta"])
		imp.NombreCuenta = textoDeFila(row["nombreCuenta"])
		imp.Periodo = textoDeFila(row["periodo"])
		imp.Fecha = fechaDeFila(row["fecha"])
		imp.Importe = importeDeFila(row["importe"])
		imp.Observacion = textoDeFila(row["observacion"])
		impuestos = append(impuestos, imp)
	}

	// Pagos individuales de todos los impuestos. Se leen una sola vez y se
	// anidan en cada uno, de modo que ImportePago(), Saldo() y
	// CantidadPagos() queden listos para la tabla y para el detalle.
	pagosQuery := fmt.Sprintf(
		"SELECT id, idRegistro, fecha, Importe, usuariUM FROM pagos WHERE tabla = %d ORDER BY fecha ASC, id ASC",
		TablaPagoImpuestos)
	dtPagos, err := db.con.MuestraDatosDT(pagosQuery)
	if err != nil {
		return nil, err
	}

	indice := make(map[int]int, len(impuestos))
	for i := range impuestos {
		indice[impuestos[i].Id] = i
	}

	for _, row := range dtPagos {
		p := modelos.PagoImpuesto{}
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

		// Los pagos sin impuesto asociado se descartan.
		if i, ok := indice[p.IdRegistro]; ok {
			impuestos[i].Pagos = append(impuestos[i].Pagos, p)
		}
	}

	return impuestos, nil
}

// AgregarImpuesto inserta un impuesto en la tabla impuestos y devuelve su id.
func (db *DBImpuestos) AgregarImpuesto(i modelos.Impuesto) (int, error) {
	sq := fmt.Sprintf(
		"INSERT INTO impuestos (cuenta, periodo, fecha, importe, observacion, usuarioUM) VALUES ('%s', '%s', '%s', %f, '%s', %d)",
		escaparSQL(i.Cuenta), escaparSQL(i.Periodo), fechaADB(i.Fecha),
		i.Importe, escaparSQL(i.Observacion), i.UsuarioUM,
	)
	id, err := db.con.TransaccionID(sq)
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

// AgregarPagoImpuesto inserta un pago en la tabla pagos. El campo tabla
// siempre toma el valor constante TablaPagoImpuestos y idRegistro el id del
// impuesto.
func (db *DBImpuestos) AgregarPagoImpuesto(p modelos.PagoImpuesto) error {
	sq := fmt.Sprintf(
		"INSERT INTO pagos (tabla, idRegistro, fecha, Importe, usuariUM) VALUES (%d, %d, '%s', %f, %d)",
		TablaPagoImpuestos, p.IdRegistro, fechaADB(p.Fecha), p.Importe, p.UsuarioUM,
	)
	return db.con.Transaccion(sq)
}
