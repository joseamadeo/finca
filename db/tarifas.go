package db

import (
	"fmt"

	"finca/modelos"
)

// DBTarifas agrupa las instrucciones SQL de la pantalla Tarifas.
type DBTarifas struct {
	con *Conexion
}

// NewDBTarifas usa la conexión singleton definida en conexion.go.
func NewDBTarifas() (*DBTarifas, error) {
	con, err := GetInstance()
	if err != nil {
		return nil, err
	}
	return &DBTarifas{
		con: con,
	}, nil
}

// cuentaSQL devuelve el valor listo para INSERT/UPDATE. Una cuenta vacía se
// guarda como NULL, que identifica a las tarifas genéricas heredadas de antes
// de que existiera la columna.
func cuentaSQL(cuenta string) string {
	if cuenta == "" {
		return "NULL"
	}
	return "'" + escaparSQL(cuenta) + "'"
}

// ListarTarifas devuelve todos los precios ordenados por fecha de vigencia y,
// dentro de la misma fecha, por cuenta (las genéricas primero). La unidad y el
// id solo desempatan; la grilla se ordena por Desde y cuenta.
func (db *DBTarifas) ListarTarifas() ([]modelos.Tarifa, error) {
	query := `SELECT id, desde, importe, unidad, cuenta, usuarioUM
		FROM tarifas
		ORDER BY desde ASC, cuenta ASC, unidad ASC, id ASC`
	dt, err := db.con.MuestraDatosDT(query)
	if err != nil {
		return nil, err
	}

	var tarifas []modelos.Tarifa
	for _, row := range dt {
		t := modelos.Tarifa{}
		if v, ok := row["id"].(int64); ok {
			t.Id = int(v)
		}
		if v, ok := row["usuarioUM"].(int64); ok {
			t.UsuarioUM = int(v)
		}
		t.Desde = fechaDeFila(row["desde"])
		t.Importe = importeDeFila(row["importe"])
		t.Unidad = textoDeFila(row["unidad"])
		t.Cuenta = textoDeFila(row["cuenta"])
		tarifas = append(tarifas, t)
	}
	return tarifas, nil
}

// AgregarTarifa inserta un precio nuevo y devuelve su id. No guarda el año:
// se obtiene de la fecha de vigencia con YEAR(desde).
func (db *DBTarifas) AgregarTarifa(t modelos.Tarifa) (int, error) {
	sq := fmt.Sprintf(
		"INSERT INTO tarifas (desde, importe, unidad, cuenta, usuarioUM) VALUES ('%s', %f, '%s', %s, %d)",
		fechaADB(t.Desde), t.Importe,
		escaparSQL(t.Unidad), cuentaSQL(t.Cuenta), t.UsuarioUM,
	)
	id, err := db.con.TransaccionID(sq)
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

// ModificarTarifa actualiza el precio con el id indicado. Si al cambiar la
// fecha, la cuenta, la unidad o el importe se choca con la clave única
// (cuenta, unidad, desde, importe), MySQL devuelve un error "Duplicate entry"
// que la pantalla muestra traducido.
func (db *DBTarifas) ModificarTarifa(t modelos.Tarifa) error {
	sq := fmt.Sprintf(
		"UPDATE tarifas SET desde='%s', importe=%f, unidad='%s', cuenta=%s, usuarioUM=%d WHERE id=%d",
		fechaADB(t.Desde), t.Importe,
		escaparSQL(t.Unidad), cuentaSQL(t.Cuenta), t.UsuarioUM, t.Id,
	)
	return db.con.Transaccion(sq)
}
