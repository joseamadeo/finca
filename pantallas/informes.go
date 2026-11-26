package pantallas

import (
	"finca/db"
	"finca/modelos"
	"finca/reportes"
	"finca/utils"
	"finca/visorpdf"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/diamondburned/gotk4/pkg/pango"
	"github.com/joseamadeo/appgtk/entradas"
)

// NewInformes arma la pantalla del sub-menú "Informe > Por Empleado":
// período, obrero, generación del PDF y vista previa embebida.
func NewInformes(contenedor *gtk.Box, win *gtk.Window, usuarioUM int) {
	_ = usuarioUM

	raiz := gtk.NewBox(gtk.OrientationVertical, 10)
	raiz.SetMarginStart(12)
	raiz.SetMarginEnd(12)
	raiz.SetMarginTop(10)
	raiz.SetMarginBottom(10)
	contenedor.Append(raiz)

	lblTitulo := gtk.NewLabel("")
	lblTitulo.SetMarkup("<b>Informe por Empleado</b>")
	lblTitulo.SetXAlign(0)
	raiz.Append(lblTitulo)

	// 1. Filtros.
	filtros := gtk.NewBox(gtk.OrientationHorizontal, 8)
	filtros.SetMarginBottom(4)

	lblDesde := gtk.NewLabel("Desde:")
	lblDesde.SetHAlign(gtk.AlignEnd)
	txtDesde := entradas.NewFecha()

	lblHasta := gtk.NewLabel("Hasta:")
	lblHasta.SetHAlign(gtk.AlignEnd)
	txtHasta := entradas.NewFecha()

	hoy := time.Now()
	primerDia := time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, hoy.Location())
	_ = txtDesde.SetFecha(primerDia.Format("02/01/2006"))
	_ = txtHasta.SetFecha(hoy.Format("02/01/2006"))

	lblEmpleado := gtk.NewLabel("Empleado:")
	lblEmpleado.SetHAlign(gtk.AlignEnd)

	// Igual que en la pantalla Trabajos: solo se ofrecen obreros activos.
	var obreros []modelos.Obrero
	dbObreros, err := db.NewDBObreros()
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudo conectar con la base de datos: %v", err))
	} else {
		lista, errLista := dbObreros.ListarObreros()
		if errLista != nil {
			mostrarErrorCooperativa(win, "Error de conexión",
				fmt.Sprintf("No se pudo obtener el padrón de obreros: %v", errLista))
		} else {
			for _, o := range lista {
				if o.Activo {
					obreros = append(obreros, o)
				}
			}
		}
	}

	var opciones []string
	for _, o := range obreros {
		opciones = append(opciones, o.Nombre)
	}
	cmbEmpleado := gtk.NewDropDownFromStrings(opciones)
	cmbEmpleado.SetHExpand(true)
	if len(opciones) > 0 {
		cmbEmpleado.SetSelected(0)
	}

	btnGenerar := gtk.NewButtonWithLabel("Generar informe")
	btnGenerar.SetSensitive(len(obreros) > 0)

	filtros.Append(lblDesde)
	filtros.Append(txtDesde)
	filtros.Append(lblHasta)
	filtros.Append(txtHasta)
	filtros.Append(lblEmpleado)
	filtros.Append(cmbEmpleado)
	filtros.Append(btnGenerar)
	raiz.Append(filtros)

	lblResumen := gtk.NewLabel("Seleccione el empleado y el período, luego presione Generar informe.")
	lblResumen.SetXAlign(0)
	lblResumen.AddCSSClass("text-primary")
	raiz.Append(lblResumen)

	lblRuta := gtk.NewLabel("")
	lblRuta.SetXAlign(0)
	lblRuta.SetEllipsize(pango.EllipsizeEnd)
	lblRuta.SetSelectable(true)
	raiz.Append(lblRuta)

	var visorActual *visorpdf.Visor

	btnGenerar.ConnectClicked(func() {
		desde, err := txtDesde.GetFecha()
		if err != nil {
			mostrarErrorCooperativa(win, "Fecha inválida",
				"Ingrese una fecha válida en formato DD/MM/AAAA.")
			return
		}
		hasta, err := txtHasta.GetFecha()
		if err != nil {
			mostrarErrorCooperativa(win, "Fecha inválida",
				"Ingrese una fecha válida en formato DD/MM/AAAA.")
			return
		}
		if desde.After(hasta) {
			mostrarErrorCooperativa(win, "Rango inválido",
				"La fecha 'Desde' no puede ser posterior a la fecha 'Hasta'.")
			return
		}

		indice := int(cmbEmpleado.Selected())
		if indice < 0 || indice >= len(obreros) {
			mostrarErrorCooperativa(win, "Empleado no seleccionado",
				"Seleccione un empleado del padrón de obreros activos.")
			return
		}
		obrero := obreros[indice]

		dbTrabajos, err := db.NewDBTrabajos()
		if err != nil {
			mostrarErrorCooperativa(win, "Error de conexión",
				fmt.Sprintf("No se pudo conectar con la base de datos: %v", err))
			return
		}
		todos, err := dbTrabajos.ListarTrabajos()
		if err != nil {
			mostrarErrorCooperativa(win, "Error de consulta",
				fmt.Sprintf("No se pudieron obtener los trabajos: %v", err))
			return
		}

		trabajos := reportes.FiltrarTrabajos(todos, obrero.Id, desde, hasta)
		if len(trabajos) == 0 {
			utils.MostrarInformacion(win, "Sin datos",
				"No hay trabajos registrados para ese empleado en el período seleccionado.")
			return
		}

		documentos, err := os.UserHomeDir()
		if err != nil || strings.TrimSpace(documentos) == "" {
			documentos = os.TempDir()
		} else {
			documentos = filepath.Join(documentos, "Documents")
		}
		nombre := fmt.Sprintf("InformePorEmpleado_%s_%s_a_%s.pdf",
			slugNombre(obrero.Nombre), desde.Format("20060102"), hasta.Format("20060102"))
		destino := filepath.Join(documentos, "Informes Finca", nombre)

		ruta, err := reportes.GenerarInformePorEmpleado(destino, obrero, desde, hasta, trabajos)
		if err != nil {
			mostrarErrorCooperativa(win, "Error al generar el informe", err.Error())
			return
		}

		if visorActual != nil {
			raiz.Remove(visorActual)
		}
		visor, err := visorpdf.New(ruta)
		if err != nil {
			mostrarErrorCooperativa(win, "Error al mostrar el informe", err.Error())
			return
		}
		visorActual = visor
		raiz.Append(visor)

		totales := reportes.CalcularTotales(trabajos)
		lblResumen.SetText(fmt.Sprintf(
			"%d trabajos | Importe: %s | Pagado: %s | Saldo: %s",
			len(trabajos),
			reportes.FormatearMoneda(totales.Importe),
			reportes.FormatearMoneda(totales.Pagado),
			reportes.FormatearMoneda(totales.Saldo),
		))
		lblRuta.SetText(ruta)
	})
}

// slugNombre convierte el nombre del obrero en un fragmento seguro para el
// nombre de archivo, conservando las letras y reemplazando los acentos.
func slugNombre(texto string) string {
	acentos := map[rune]rune{
		'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ñ': 'n',
		'Á': 'A', 'É': 'E', 'Í': 'I', 'Ó': 'O', 'Ú': 'U', 'Ñ': 'N',
	}
	return strings.Map(func(r rune) rune {
		if reemplazo, ok := acentos[r]; ok {
			return reemplazo
		}
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, strings.TrimSpace(texto))
}
