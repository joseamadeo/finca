package db

import (
	"finca/modelos"
	"fmt"
	"strconv"
	"time"
)

type DBCooperativa struct {
	con *Conexion
}

// NewDBUsuarios constructor
func NewDBCooperativo() (*DBCooperativa, error) {
	con, err := GetInstance()
	if err != nil {
		return nil, err
	}
	return &DBCooperativa{
		con: con,
	}, nil
}

// PrefijoCuentaCorriente identifica en la tabla cuentas a las cuentas
// corrientes administradas desde la cooperativa.
const PrefijoCuentaCorriente = "1-04-"

func (db *DBCooperativa) ObtenerCuentaContable() ([]modelos.Cuenta, error) {
	consulta := fmt.Sprintf(`SELECT numero, nombre FROM cuentas 
	          WHERE numero LIKE "%s%%" AND imputable = 1 
	          ORDER BY numero`, PrefijoCuentaCorriente)
	filas, err := db.con.MuestraDatosDT(consulta)
	if err != nil {
		return nil, err
	}
	var cuentas []modelos.Cuenta
	for _, fila := range filas {
		cuenta := modelos.Cuenta{
			Numero: fmt.Sprintf("%v", fila["numero"]),
			Nombre: fmt.Sprintf("%v", fila["nombre"]),
		}
		cuentas = append(cuentas, cuenta)
	}
	return cuentas, nil
}

// TablaPagoElectrica es el valor constante que identifica en pagos.tabla a
// los pagos asociados a registros de la tabla electrica.
const TablaPagoElectrica = 1

// AgregarPago inserta un pago en la tabla pagos. El campo tabla siempre toma
// el valor constante TablaPagoElectrica.
func (db *DBCooperativa) AgregarPago(p modelos.Pago) error {
	sq := fmt.Sprintf(
		"INSERT INTO pagos (tabla, idRegistro, fecha, Importe, usuariUM) VALUES (%d, %d, '%s', %f, %d)",
		TablaPagoElectrica, p.IdRegistro, p.Fecha, p.Importe, p.UsuarioUM,
	)
	return db.con.Transaccion(sq)
}

// ListarPagos devuelve los pagos individuales asociados a un registro de la
// tabla electrica, ordenados por fecha.
func (db *DBCooperativa) ListarPagos(idRegistro int) ([]modelos.Pago, error) {
	query := fmt.Sprintf(
		"SELECT id, idRegistro, fecha, Importe, usuariUM FROM pagos WHERE tabla = %d AND idRegistro = %d ORDER BY fecha ASC, id ASC",
		TablaPagoElectrica, idRegistro,
	)
	dt, err := db.con.MuestraDatosDT(query)
	if err != nil {
		return nil, err
	}
	var pagos []modelos.Pago
	for _, row := range dt {
		p := modelos.Pago{}
		if v, ok := row["id"].(int64); ok {
			p.Id = int(v)
		}
		if v, ok := row["idRegistro"].(int64); ok {
			p.IdRegistro = int(v)
		}
		switch v := row["fecha"].(type) {
		case string:
			p.Fecha = v
		case time.Time:
			p.Fecha = v.Format("02/01/2006")
		}
		switch v := row["Importe"].(type) {
		case float64:
			p.Importe = v
		case int64:
			p.Importe = float64(v)
		case string:
			p.Importe, _ = strconv.ParseFloat(v, 64)
		}
		if v, ok := row["usuariUM"].(int64); ok {
			p.UsuarioUM = int(v)
		}
		pagos = append(pagos, p)
	}
	return pagos, nil
}

// AgregarFactura inserta un nuevo registro en la tabla electrica
func (db *DBCooperativa) AgregarFactura(f modelos.Factura) error {
	sq := fmt.Sprintf(
		"INSERT INTO electrica (cuenta, numero, periodo, Alta, baja, importe, fechaVencimiento, usuarioUM) VALUES ('%s', %d, '%s', %d, %d, %f, '%s', %d)",
		f.Cuenta, f.Numero, f.Periodo, f.Alta, f.Baja, f.Importe, f.FechaVencimiento, f.UsuarioUM,
	)
	return db.con.Transaccion(sq)
}

// ListarFacturas devuelve las facturas registradas para una cuenta corriente
func (db *DBCooperativa) ListarFacturas() ([]modelos.Factura, error) {
	query := fmt.Sprintf(`SELECT f.id, f.cuenta, f.numero, f.periodo, f.Alta, f.baja, f.importe, f.fechaVencimiento,
			c.nombre AS nombreCuenta,
			COALESCE(p.total, 0) AS importePago,
			p.ultima AS fechaPago,
			COALESCE(p.cantidad, 0) AS cantidadPagos
		FROM electrica f
		JOIN cuentas c ON c.numero = f.cuenta
		LEFT JOIN (
			SELECT idRegistro, SUM(Importe) AS total, MAX(fecha) AS ultima, COUNT(*) AS cantidad
			FROM pagos
			WHERE tabla = %d
			GROUP BY idRegistro
		) p ON p.idRegistro = f.id
		ORDER BY
			CASE
				WHEN CHAR_LENGTH(SUBSTRING_INDEX(f.periodo, '/', -1)) = 2
					THEN 2000 + CAST(SUBSTRING_INDEX(f.periodo, '/', -1) AS UNSIGNED)
				ELSE CAST(SUBSTRING_INDEX(f.periodo, '/', -1) AS UNSIGNED)
			END ASC,
			CAST(SUBSTRING_INDEX(f.periodo, '/', 1) AS UNSIGNED) ASC`, TablaPagoElectrica)
	dt, err := db.con.MuestraDatosDT(query)
	if err != nil {
		return nil, err
	}
	var facturas []modelos.Factura
	for _, row := range dt {
		f := modelos.Factura{}
		if v, ok := row["id"].(int64); ok {
			f.Id = int(v)
		}
		if v, ok := row["cuenta"].(string); ok {
			f.Cuenta = v
		}
		if v, ok := row["numero"].(int64); ok {
			f.Numero = int(v)
		}
		if v, ok := row["periodo"].(string); ok {
			f.Periodo = v
		}
		if v, ok := row["Alta"].(int64); ok {
			f.Alta = int(v)
		}
		if v, ok := row["baja"].(int64); ok {
			f.Baja = int(v)
		}
		switch v := row["importe"].(type) {
		case float64:
			f.Importe = v
		case int64:
			f.Importe = float64(v)
		case string:
			f.Importe, _ = strconv.ParseFloat(v, 64)
		}
		if v, ok := row["fechaVencimiento"].(string); ok {
			f.FechaVencimiento = v
		}
		if t, ok := row["fechaVencimiento"].(time.Time); ok {
			f.FechaVencimiento = t.Format("02/01/2006")
		}
		if v, ok := row["nombreCuenta"].(string); ok {
			f.NombreCuenta = v
		}
		switch v := row["importePago"].(type) {
		case float64:
			f.ImportePago = v
		case int64:
			f.ImportePago = float64(v)
		case string:
			f.ImportePago, _ = strconv.ParseFloat(v, 64)
		}
		switch v := row["fechaPago"].(type) {
		case string:
			f.FechaPago = v
		case time.Time:
			f.FechaPago = v.Format("02/01/2006")
		}
		if v, ok := row["cantidadPagos"].(int64); ok {
			f.CantidadPagos = int(v)
		}
		f.Saldo = f.Importe - f.ImportePago
		facturas = append(facturas, f)
	}
	return facturas, nil
}
