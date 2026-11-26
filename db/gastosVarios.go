package db

import (
	"finca/modelos"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// TablaPagoGastoVarios es el valor constante que identifica en pagos.tabla a
// los pagos asociados a registros de la tabla gastos. Coincide con el id 2 de
// la tabla tbpago ("gasto varios").
const TablaPagoGastoVarios = 2

// DBGastosVarios agrupa las instrucciones SQL de la pantalla Gastos Varios.
type DBGastosVarios struct {
	con *Conexion
}

// NewDBGastosVarios usa la conexión singleton definida en conexion.go.
func NewDBGastosVarios() (*DBGastosVarios, error) {
	con, err := GetInstance()
	if err != nil {
		return nil, err
	}
	return &DBGastosVarios{
		con: con,
	}, nil
}

// ListarGastos devuelve los gastos ordenados por fecha y, dentro de la misma
// fecha, por cuenta (con el id como desempate), con el nombre de la cuenta
// (JOIN con cuentas) y con sus pagos individuales anidados en Gasto.Pagos.
func (db *DBGastosVarios) ListarGastos() ([]modelos.Gasto, error) {
	query := `SELECT g.id, g.cuenta, g.fecha, g.cantidad, g.importe, g.trabajo,
			g.observacion, g.usuarioUM, c.nombre AS nombreCuenta
		FROM gastos g
		LEFT JOIN cuentas c ON c.numero = g.cuenta
		ORDER BY g.fecha ASC, g.cuenta ASC, g.id ASC`
	dt, err := db.con.MuestraDatosDT(query)
	if err != nil {
		return nil, err
	}

	var gastos []modelos.Gasto
	for _, row := range dt {
		g := modelos.Gasto{}
		if v, ok := row["id"].(int64); ok {
			g.Id = int(v)
		}
		if v, ok := row["usuarioUM"].(int64); ok {
			g.UsuarioUM = int(v)
		}
		g.Cuenta = textoDeFila(row["cuenta"])
		g.NombreCuenta = textoDeFila(row["nombreCuenta"])
		g.Fecha = fechaDeFila(row["fecha"])
		g.Cantidad = importeDeFila(row["cantidad"])
		g.Importe = importeDeFila(row["importe"])
		g.Trabajo = textoDeFila(row["trabajo"])
		g.Observacion = textoDeFila(row["observacion"])
		gastos = append(gastos, g)
	}

	// Pagos individuales de todos los gastos. Se leen una sola vez y se
	// anidan en cada gasto, de modo que ImportePago(), Saldo() y
	// CantidadPagos() queden listos para la tabla y para el detalle.
	pagosQuery := fmt.Sprintf(
		"SELECT id, idRegistro, fecha, Importe, usuariUM FROM pagos WHERE tabla = %d ORDER BY fecha ASC, id ASC",
		TablaPagoGastoVarios)
	dtPagos, err := db.con.MuestraDatosDT(pagosQuery)
	if err != nil {
		return nil, err
	}

	indice := make(map[int]int, len(gastos))
	for i := range gastos {
		indice[gastos[i].Id] = i
	}

	for _, row := range dtPagos {
		p := modelos.PagoGasto{}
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

		// Los pagos sin gasto asociado se descartan.
		if i, ok := indice[p.IdRegistro]; ok {
			gastos[i].Pagos = append(gastos[i].Pagos, p)
		}
	}

	return gastos, nil
}

// AgregarGasto inserta un gasto en la tabla gastos y devuelve su id generado.
func (db *DBGastosVarios) AgregarGasto(g modelos.Gasto) (int, error) {
	sq := fmt.Sprintf(
		"INSERT INTO gastos (cuenta, fecha, cantidad, importe, trabajo, observacion, usuarioUM) VALUES ('%s', '%s', %f, %f, '%s', '%s', %d)",
		escaparSQL(g.Cuenta), fechaADB(g.Fecha), g.Cantidad, g.Importe,
		escaparSQL(g.Trabajo), escaparSQL(g.Observacion), g.UsuarioUM,
	)
	id, err := db.con.TransaccionID(sq)
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

// AgregarPagoGasto inserta un pago en la tabla pagos. El campo tabla siempre
// toma el valor constante TablaPagoGastoVarios y idRegistro el id del gasto.
func (db *DBGastosVarios) AgregarPagoGasto(p modelos.PagoGasto) error {
	sq := fmt.Sprintf(
		"INSERT INTO pagos (tabla, idRegistro, fecha, Importe, usuariUM) VALUES (%d, %d, '%s', %f, %d)",
		TablaPagoGastoVarios, p.IdRegistro, fechaADB(p.Fecha), p.Importe, p.UsuarioUM,
	)
	return db.con.Transaccion(sq)
}

// fechaADB convierte una fecha en formato DD/MM/AAAA (el que usan las
// pantallas) al formato AAAA-MM-DD que espera MySQL. La usan las tablas
// gastos, impuestos y pagos.
func fechaADB(fecha string) string {
	if t, err := time.Parse("02/01/2006", fecha); err == nil {
		return t.Format("2006-01-02")
	}
	return fecha
}

// fechaDeFila convierte una columna de tipo DATE en formato DD/MM/AAAA.
func fechaDeFila(valor interface{}) string {
	switch v := valor.(type) {
	case time.Time:
		return v.Format("02/01/2006")
	case string:
		if len(v) >= 10 {
			if t, err := time.Parse("2006-01-02", v[:10]); err == nil {
				return t.Format("02/01/2006")
			}
		}
		return v
	}
	return ""
}

// importeDeFila convierte una columna DECIMAL en float64.
func importeDeFila(valor interface{}) float64 {
	switch v := valor.(type) {
	case float64:
		return v
	case int64:
		return float64(v)
	case string:
		f, _ := strconv.ParseFloat(v, 64)
		return f
	}
	return 0
}

// enteroDeFila convierte una columna numérica en int64. Si el valor es NULL
// o de otro tipo devuelve 0, para que una fila mal cargada no provoque un
// panic de conversión de tipo.
func enteroDeFila(valor interface{}) int64 {
	switch v := valor.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case []byte:
		n, _ := strconv.ParseInt(string(v), 10, 64)
		return n
	case string:
		n, _ := strconv.ParseInt(v, 10, 64)
		return n
	}
	return 0
}

// textoDeFila devuelve la columna como texto, o vacío si es NULL.
func textoDeFila(valor interface{}) string {
	if valor == nil {
		return ""
	}
	if s, ok := valor.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", valor)
}

// escaparSQL duplica las comillas simples para que el texto no rompa el INSERT.
func escaparSQL(texto string) string {
	return strings.ReplaceAll(texto, "'", "''")
}
