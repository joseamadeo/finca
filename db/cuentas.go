package db

import (
	"fmt"
)

// DBCuentas representa una cuenta del plan. Además de sus datos, guarda la
// relación con las tarifas: qué unidades de pago acepta la cuenta, de las
// formas en que se calcula el monto (ver modelos.UnidadesTarifa). Solo la
// cuenta 1-03-01-04 Cosecha Uva tiene marcadas las fichas.
type DBCuentas struct {
	con           *Conexion
	Numero        string
	IngresoEgreso bool
	Imputable     bool
	Nombre        string
	UsuarioUM     int

	PagaHoras          bool
	PagaHileras        bool
	PagaPalos          bool
	PagaFichasTintas   bool
	PagaFichasCriollas bool
	PagaTarea          bool
}

func NewDBCuentas() (*DBCuentas, error) {
	con, err := GetInstance()
	if err != nil {
		return nil, err
	}
	return &DBCuentas{
		con: con,
	}, nil
}

func (db *DBCuentas) ListaCuentas() ([]*DBCuentas, error) {
	query := "SELECT numero, ingresoEgreso, imputable, nombre, " +
		"pagaHoras, pagaHileras, pagaPalos, pagaFichasTintas, pagaFichasCriollas, pagaTarea " +
		"FROM cuentas ORDER BY numero"
	rows, err := db.con.MuestraDatosDT(query)

	if err != nil {
		return nil, err
	}

	var cuentas []*DBCuentas
	for _, fila := range rows {
		// Las columnas pueden venir NULL en la base: enteroDeFila trata el
		// NULL como 0 y textoDeFila como cadena vacia, asi la pantalla de
		// Cuentas no se cae con un panic de conversion de tipo.
		cuenta := &DBCuentas{
			Numero:             textoDeFila(fila["numero"]),
			IngresoEgreso:      enteroDeFila(fila["ingresoEgreso"]) == 1,
			Imputable:          enteroDeFila(fila["imputable"]) == 1,
			Nombre:             textoDeFila(fila["nombre"]),
			PagaHoras:          enteroDeFila(fila["pagaHoras"]) == 1,
			PagaHileras:        enteroDeFila(fila["pagaHileras"]) == 1,
			PagaPalos:          enteroDeFila(fila["pagaPalos"]) == 1,
			PagaFichasTintas:   enteroDeFila(fila["pagaFichasTintas"]) == 1,
			PagaFichasCriollas: enteroDeFila(fila["pagaFichasCriollas"]) == 1,
			PagaTarea:          enteroDeFila(fila["pagaTarea"]) == 1,
		}
		cuentas = append(cuentas, cuenta)
	}
	return cuentas, nil
}

// AgregarCuenta inserta un nuevo registro
func (db *DBCuentas) AgregarCuenta() error {
	sq := fmt.Sprintf(
		"INSERT INTO cuentas(numero, nombre, ingresoEgreso, imputable, "+
			"pagaHoras, pagaHileras, pagaPalos, pagaFichasTintas, pagaFichasCriollas, pagaTarea, usuarioUM) "+
			"VALUES ('%s', '%s', %t, %t, %t, %t, %t, %t, %t, %t, %d)",
		db.Numero, db.Nombre, db.IngresoEgreso, db.Imputable,
		db.PagaHoras, db.PagaHileras, db.PagaPalos,
		db.PagaFichasTintas, db.PagaFichasCriollas, db.PagaTarea,
		db.UsuarioUM)
	return db.con.Transaccion(sq)
}

// ModificarCuenta actualiza un registro existente
func (db *DBCuentas) ModificarCuenta(CuentaModificada string) error {
	sq := fmt.Sprintf(
		"UPDATE cuentas SET numero='%s', nombre='%s', ingresoEgreso=%t, imputable=%t, "+
			"pagaHoras=%t, pagaHileras=%t, pagaPalos=%t, pagaFichasTintas=%t, "+
			"pagaFichasCriollas=%t, pagaTarea=%t, usuarioUM=%d WHERE numero='%s'",
		db.Numero, db.Nombre, db.IngresoEgreso, db.Imputable,
		db.PagaHoras, db.PagaHileras, db.PagaPalos,
		db.PagaFichasTintas, db.PagaFichasCriollas, db.PagaTarea,
		db.UsuarioUM, CuentaModificada)
	return db.con.Transaccion(sq)
}
