package modelos

// Obrero representa a una persona del padrón de obreros de la finca.
//
// Es la tabla maestra: guarda quién es y cómo contactarlo. El detalle de lo
// que trabajó y lo que se le pagó se relaciona desde otras tablas.
type Obrero struct {
	Id          int
	Nombre      string // Apellido y nombre
	Cuit        string // CUIT / CUIL, formato XX-XXXXXXXX-X
	Telefono    string
	Activo      bool // false = ex obrero
	MercadoPago string
	Observacion string
	UsuarioUM   int
}
