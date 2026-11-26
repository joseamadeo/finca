package db

import (
	"finca/modelos"
	"fmt"
	"strings"
)

// DBObreros agrupa las instrucciones SQL del padrón de obreros.
type DBObreros struct {
	con *Conexion
}

// NewDBObreros usa la conexión singleton definida en conexion.go.
func NewDBObreros() (*DBObreros, error) {
	con, err := GetInstance()
	if err != nil {
		return nil, err
	}
	return &DBObreros{
		con: con,
	}, nil
}

// ListarObreros devuelve el padrón ordenado alfabéticamente por nombre.
func (db *DBObreros) ListarObreros() ([]modelos.Obrero, error) {
	query := `SELECT id, nombre, cuit, telefono, activo, mercadopago, observacion, usuarioUM
		FROM obreros
		ORDER BY nombre ASC`
	dt, err := db.con.MuestraDatosDT(query)
	if err != nil {
		return nil, err
	}

	var obreros []modelos.Obrero
	for _, row := range dt {
		o := modelos.Obrero{}
		if v, ok := row["id"].(int64); ok {
			o.Id = int(v)
		}
		if v, ok := row["usuarioUM"].(int64); ok {
			o.UsuarioUM = int(v)
		}
		o.Nombre = textoDeFila(row["nombre"])
		o.Cuit = textoDeFila(row["cuit"])
		o.Telefono = textoDeFila(row["telefono"])
		o.Activo = enteroDeFila(row["activo"]) == 1
		o.MercadoPago = textoDeFila(row["mercadopago"])
		o.Observacion = textoDeFila(row["observacion"])
		obreros = append(obreros, o)
	}

	return obreros, nil
}

// AgregarObrero inserta un obrero nuevo en el padrón y devuelve su id.
func (db *DBObreros) AgregarObrero(o modelos.Obrero) (int, error) {
	sq := fmt.Sprintf(
		"INSERT INTO obreros (nombre, cuit, telefono, activo, mercadopago, observacion, usuarioUM) VALUES ('%s', %s, %s, %t, %s, %s, %d)",
		escaparSQL(o.Nombre), textoONulo(o.Cuit), textoONulo(o.Telefono),
		o.Activo, textoONulo(o.MercadoPago), textoONulo(o.Observacion), o.UsuarioUM,
	)
	id, err := db.con.TransaccionID(sq)
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

// ModificarObrero actualiza el obrero con el id indicado.
func (db *DBObreros) ModificarObrero(o modelos.Obrero) error {
	sq := fmt.Sprintf(
		"UPDATE obreros SET nombre='%s', cuit=%s, telefono=%s, activo=%t, mercadopago=%s, observacion=%s, usuarioUM=%d WHERE id=%d",
		escaparSQL(o.Nombre), textoONulo(o.Cuit), textoONulo(o.Telefono),
		o.Activo, textoONulo(o.MercadoPago), textoONulo(o.Observacion), o.UsuarioUM, o.Id,
	)
	return db.con.Transaccion(sq)
}

// textoONulo devuelve NULL cuando el texto está vacío. Así las columnas
// opcionales no guardan dos veces una cadena vacía, cosa que rompería el
// índice único de cuit (MySQL solo permite varios NULL, no varios '').
func textoONulo(texto string) string {
	if strings.TrimSpace(texto) == "" {
		return "NULL"
	}
	return "'" + escaparSQL(texto) + "'"
}
