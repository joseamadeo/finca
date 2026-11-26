package db

import (
	"finca/modelos"
	"fmt"
)

// TablaPagoContador es el valor constante que identifica en pagos.tabla a
// los pagos asociados a registros de la tabla contador. Coincide con el id 4
// de la tabla tbpago ("contador").
const TablaPagoContador = 4

// DBContador agrupa las instrucciones SQL de la pantalla Contador.
type DBContador struct {
	con *Conexion
}

// NewDBContador usa la conexión singleton definida en conexion.go.
func NewDBContador() (*DBContador, error) {
	con, err := GetInstance()
	if err != nil {
		return nil, err
	}
	return &DBContador{
		con: con,
	}, nil
}

// ListarContadores devuelve los registros ordenados por fecha y, dentro de la
// misma fecha, por cuenta (con el id como desempate), con el nombre de la
// cuenta (LEFT JOIN con cuentas) y con sus pagos individuales anidados en
// Contador.Pagos.
func (db *DBContador) ListarContadores() ([]modelos.Contador, error) {
	query := `SELECT c.id, c.cuenta, c.periodo, c.fecha, c.importe,
			c.observacion, c.usuarioUM, cu.nombre AS nombreCuenta
		FROM contador c
		LEFT JOIN cuentas cu ON cu.numero = c.cuenta
		ORDER BY c.fecha ASC, c.cuenta ASC, c.id ASC`
	dt, err := db.con.MuestraDatosDT(query)
	if err != nil {
		return nil, err
	}

	var registros []modelos.Contador
	for _, row := range dt {
		reg := modelos.Contador{}
		if v, ok := row["id"].(int64); ok {
			reg.Id = int(v)
		}
		if v, ok := row["usuarioUM"].(int64); ok {
			reg.UsuarioUM = int(v)
		}
		reg.Cuenta = textoDeFila(row["cuenta"])
		reg.NombreCuenta = textoDeFila(row["nombreCuenta"])
		reg.Periodo = textoDeFila(row["periodo"])
		reg.Fecha = fechaDeFila(row["fecha"])
		reg.Importe = importeDeFila(row["importe"])
		reg.Observacion = textoDeFila(row["observacion"])
		registros = append(registros, reg)
	}

	// Pagos individuales de todos los registros. Se leen una sola vez y se
	// anidan en cada uno, de modo que ImportePago(), Saldo() y
	// CantidadPagos() queden listos para la tabla y para el detalle.
	pagosQuery := fmt.Sprintf(
		"SELECT id, idRegistro, fecha, Importe, usuariUM FROM pagos WHERE tabla = %d ORDER BY fecha ASC, id ASC",
		TablaPagoContador)
	dtPagos, err := db.con.MuestraDatosDT(pagosQuery)
	if err != nil {
		return nil, err
	}

	indice := make(map[int]int, len(registros))
	for i := range registros {
		indice[registros[i].Id] = i
	}

	for _, row := range dtPagos {
		p := modelos.PagoContador{}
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

		// Los pagos sin registro asociado se descartan.
		if i, ok := indice[p.IdRegistro]; ok {
			registros[i].Pagos = append(registros[i].Pagos, p)
		}
	}

	return registros, nil
}

// AgregarContador inserta un registro en la tabla contador y devuelve su id.
func (db *DBContador) AgregarContador(c modelos.Contador) (int, error) {
	sq := fmt.Sprintf(
		"INSERT INTO contador (cuenta, periodo, fecha, importe, observacion, usuarioUM) VALUES ('%s', '%s', '%s', %f, '%s', %d)",
		escaparSQL(c.Cuenta), escaparSQL(c.Periodo), fechaADB(c.Fecha),
		c.Importe, escaparSQL(c.Observacion), c.UsuarioUM,
	)
	id, err := db.con.TransaccionID(sq)
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

// AgregarPagoContador inserta un pago en la tabla pagos. El campo tabla
// siempre toma el valor constante TablaPagoContador y idRegistro el id del
// registro de la tabla contador.
func (db *DBContador) AgregarPagoContador(p modelos.PagoContador) error {
	sq := fmt.Sprintf(
		"INSERT INTO pagos (tabla, idRegistro, fecha, Importe, usuariUM) VALUES (%d, %d, '%s', %f, %d)",
		TablaPagoContador, p.IdRegistro, fechaADB(p.Fecha), p.Importe, p.UsuarioUM,
	)
	return db.con.Transaccion(sq)
}
