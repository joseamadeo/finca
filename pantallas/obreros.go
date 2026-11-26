package pantallas

import (
	"finca/db"
	"finca/modelos"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/joseamadeo/appgtk/entradas"
	"github.com/joseamadeo/appgtk/estructuras"
)

var dbObreros, _ = db.NewDBObreros()
var obreroSeleccionado = &modelos.Obrero{}

// formatoCUIT valida el CUIT/CUIL tal como lo escribe el widget
// entradas.Cuit: 11 dígitos separados en 2-8-1.
var formatoCUIT = regexp.MustCompile(`^\d{2}-\d{8}-\d{1}$`)

// NewObreros arma el padrón de obreros: grilla arriba, formulario para crear
// y modificar abajo. Es la misma estructura que la pantalla de Cuentas.
func NewObreros(contenedor *gtk.Box, win *gtk.Window, usuarioUM int) {
	lista, err := dbObreros.ListarObreros()
	if err != nil {
		mostrarErrorObreros(win, "Error de Conexión",
			fmt.Sprintf("No se pudo obtener la lista de obreros, el error es: %v", err))
		return
	}

	columnas := []estructuras.ColumnaConfig[modelos.Obrero]{
		{
			Titulo:  "Nombre",
			Extraer: func(o modelos.Obrero) string { return o.Nombre },
			Comparar: func(a, b modelos.Obrero) int {
				return strings.Compare(a.Nombre, b.Nombre)
			},
		},
		{
			Titulo:  "CUIT",
			Extraer: func(o modelos.Obrero) string { return o.Cuit },
			Comparar: func(a, b modelos.Obrero) int {
				return strings.Compare(a.Cuit, b.Cuit)
			},
		},
		{
			Titulo:  "Teléfono",
			Extraer: func(o modelos.Obrero) string { return o.Telefono },
			Comparar: func(a, b modelos.Obrero) int {
				return strings.Compare(a.Telefono, b.Telefono)
			},
		},
		{
			Titulo: "Activo",
			Extraer: func(o modelos.Obrero) string {
				if o.Activo {
					return "Sí"
				}
				return "No"
			},
			Comparar: func(a, b modelos.Obrero) int {
				switch {
				case a.Activo == b.Activo:
					return 0
				case a.Activo:
					return -1
				default:
					return 1
				}
			},
		},
		{
			Titulo:  "MercadoPago",
			Extraer: func(o modelos.Obrero) string { return o.MercadoPago },
			Comparar: func(a, b modelos.Obrero) int {
				return strings.Compare(a.MercadoPago, b.MercadoPago)
			},
		},
		{
			Titulo:  "Observación",
			Extraer: func(o modelos.Obrero) string { return o.Observacion },
			Comparar: func(a, b modelos.Obrero) int {
				return strings.Compare(a.Observacion, b.Observacion)
			},
		},
	}

	tabla := entradas.NewTabla(lista, columnas)
	tabla.Widget.SetVExpand(true)
	tabla.Widget.SetMinContentHeight(300)
	aplicarEstiloInactivosObreros(tabla)

	// FORMULARIO
	formGrid := gtk.NewGrid()
	formGrid.SetColumnSpacing(15)
	formGrid.SetRowSpacing(10)
	formGrid.SetMarginTop(20)
	formGrid.SetMarginStart(10)

	txtNombre := entradas.NewNombrePropio("Apellido y nombre", false, 100)
	txtCuit := entradas.NewCuit()
	txtTelefono := gtk.NewEntry()
	txtTelefono.SetPlaceholderText("Teléfono de contacto")
	txtTelefono.SetMaxLength(30)
	txtTelefono.SetHExpand(true)
	swActivo := gtk.NewSwitch()
	swActivo.SetHAlign(gtk.AlignStart)
	swActivo.SetVAlign(gtk.AlignCenter)
	swActivo.SetActive(true)
	txtMercadoPago := gtk.NewEntry()
	txtMercadoPago.SetPlaceholderText("MercadoPago (alias, CVU o mail)")
	txtMercadoPago.SetMaxLength(100)
	txtMercadoPago.SetHExpand(true)
	txtObservacion := gtk.NewEntry()
	txtObservacion.SetPlaceholderText("Opcional")
	txtObservacion.SetMaxLength(200)
	txtObservacion.SetHExpand(true)

	formGrid.Attach(gtk.NewLabel("Nombre:"), 0, 0, 1, 1)
	formGrid.Attach(txtNombre, 1, 0, 1, 1)

	formGrid.Attach(gtk.NewLabel("CUIT:"), 0, 1, 1, 1)
	formGrid.Attach(txtCuit, 1, 1, 1, 1)

	formGrid.Attach(gtk.NewLabel("Teléfono:"), 0, 2, 1, 1)
	formGrid.Attach(txtTelefono, 1, 2, 1, 1)

	formGrid.Attach(gtk.NewLabel("Activo:"), 0, 3, 1, 1)
	formGrid.Attach(swActivo, 1, 3, 1, 1)

	formGrid.Attach(gtk.NewLabel("MercadoPago:"), 0, 4, 1, 1)
	formGrid.Attach(txtMercadoPago, 1, 4, 1, 1)

	formGrid.Attach(gtk.NewLabel("Observación:"), 0, 5, 1, 1)
	formGrid.Attach(txtObservacion, 1, 5, 1, 1)

	// Botones de acción
	boxAcciones := gtk.NewBox(gtk.OrientationHorizontal, 10)
	btnGuardar := gtk.NewButtonWithLabel("Guardar Nuevo")
	btnLimpiar := gtk.NewButtonWithLabel("Nuevo / Limpiar")

	boxAcciones.Append(btnGuardar)
	boxAcciones.Append(btnLimpiar)

	formGrid.Attach(boxAcciones, 1, 6, 1, 1)

	// Al seleccionar una fila de la grilla se carga en el formulario
	tabla.AlSeleccionar(func(o modelos.Obrero) {
		obreroSeleccionado = &o
		txtNombre.SetTexto(o.Nombre)
		ponerCuit(txtCuit, o.Cuit)
		txtTelefono.SetText(o.Telefono)
		swActivo.SetActive(o.Activo)
		txtMercadoPago.SetText(o.MercadoPago)
		txtObservacion.SetText(o.Observacion)
		btnGuardar.SetLabel("Guardar Obrero Seleccionado")
	})

	btnLimpiar.ConnectClicked(func() {
		tabla.Seleccion.SetSelected(gtk.InvalidListPosition)
		obreroSeleccionado = &modelos.Obrero{}
		txtNombre.SetTexto("")
		ponerCuit(txtCuit, "")
		txtTelefono.SetText("")
		swActivo.SetActive(true)
		txtMercadoPago.SetText("")
		txtObservacion.SetText("")
		btnGuardar.SetLabel("Guardar Nuevo")
	})

	btnGuardar.ConnectClicked(func() {
		dialog := gtk.NewMessageDialog(
			win,
			gtk.DialogModal,
			gtk.MessageInfo,
			gtk.ButtonsOKCancel,
		)

		nombre := txtNombre.GetTexto()
		cuit := strings.TrimSpace(txtCuit.GetCuit())

		msj := "Se encontrado los siguientes errores:"
		if len(nombre) < 4 {
			msj += "\n - Debe ingresar el apellido y nombre del obrero"
		}
		// El CUIT es opcional, pero si se cargó tiene que estar bien formado.
		if cuit != "" && !formatoCUIT.MatchString(cuit) {
			msj += "\n - El CUIT debe tener el formato XX-XXXXXXXX-X"
		}
		if msj != "Se encontrado los siguientes errores:" {
			dialog.SetTitle("Faltante de datos.")
			dialog.SetObjectProperty("text", msj)
			dialog.SetIconName("dialog-information")
			dialog.ConnectResponse(func(r int) {
				dialog.Destroy()
				return
			})
			dialog.Present()
			return
		}

		o := modelos.Obrero{
			Id:          obreroSeleccionado.Id,
			Nombre:      nombre,
			Cuit:        cuit,
			Telefono:    strings.TrimSpace(txtTelefono.Text()),
			Activo:      swActivo.Active(),
			MercadoPago: strings.TrimSpace(txtMercadoPago.Text()),
			Observacion: strings.TrimSpace(txtObservacion.Text()),
			UsuarioUM:   usuarioUM,
		}

		if btnGuardar.Label() == "Guardar Nuevo" {
			if _, err := dbObreros.AgregarObrero(o); err != nil {
				dialog.SetTitle("Error al guardar.")
				dialog.SetObjectProperty("text",
					fmt.Sprintf("No se pudo guardar el obrero nuevo, el error es: %v", err))
				dialog.SetIconName("dialog-error")
				dialog.ConnectResponse(func(r int) {
					dialog.Destroy()
					return
				})
				dialog.Present()
				return
			}
		} else {
			if err := dbObreros.ModificarObrero(o); err != nil {
				dialog.SetTitle("Error al guardar.")
				dialog.SetObjectProperty("text",
					fmt.Sprintf("No se pudo guardar el obrero actualizado, el error es: %v", err))
				dialog.SetIconName("dialog-error")
				dialog.ConnectResponse(func(r int) {
					dialog.Destroy()
					return
				})
				dialog.Present()
				return
			}
		}

		// Recargar la grilla y limpiar el formulario
		recargarObreros(win, tabla)
		tabla.Seleccion.SetSelected(gtk.InvalidListPosition)
		obreroSeleccionado = &modelos.Obrero{}

		txtNombre.SetTexto("")
		ponerCuit(txtCuit, "")
		txtTelefono.SetText("")
		swActivo.SetActive(true)
		txtMercadoPago.SetText("")
		txtObservacion.SetText("")
		btnGuardar.SetLabel("Guardar Nuevo")
	})

	vbox := gtk.NewBox(gtk.OrientationVertical, 0)
	vbox.Append(tabla.Widget)
	vbox.Append(formGrid)
	contenedor.Append(vbox)
}

// aplicarEstiloInactivosObreros agrega un bind adicional a las factories que
// crea entradas.NewTabla. El store guarda el índice real de tabla.Datos, así
// que la clase se decide en cada repintado con el estado actual del obrero;
// también funciona después de recargar la grilla.
func aplicarEstiloInactivosObreros(tabla *entradas.MiTabla[modelos.Obrero]) {
	child := tabla.Widget.Child()
	if child == nil {
		return
	}
	columnView, ok := gtk.BaseWidget(child).Cast().(*gtk.ColumnView)
	if !ok {
		return
	}
	columnas := columnView.Columns()
	if columnas == nil {
		return
	}

	for i := uint(0); i < columnas.NItems(); i++ {
		item := columnas.Item(i)
		if item == nil {
			continue
		}
		col, ok := item.Cast().(*gtk.ColumnViewColumn)
		if !ok {
			continue
		}
		factory := col.Factory()
		if factory == nil {
			continue
		}
		factorySignal, ok := factory.Cast().(*gtk.SignalListItemFactory)
		if !ok {
			continue
		}
		factorySignal.ConnectBind(func(obj *glib.Object) {
			celda, ok := obj.Cast().(*gtk.ColumnViewCell)
			if !ok {
				return
			}
			hijo := celda.Child()
			if hijo == nil {
				return
			}
			etiqueta := gtk.BaseWidget(hijo)
			// Las celdas se reciclan: sacar la clase antes evita que un
			// obrero inactivo "herede" el color al cambiar de fila.
			etiqueta.RemoveCSSClass("obrero-inactivo")
			// El label ocupa toda la celda para que el fondo pinte la fila.
			etiqueta.SetHExpand(true)
			etiqueta.SetVExpand(true)
			if lbl, ok := etiqueta.Cast().(*gtk.Label); ok {
				lbl.SetXAlign(0)
			}

			modelo := celda.Item()
			if modelo == nil {
				return
			}
			strObj, ok := modelo.Cast().(*gtk.StringObject)
			if !ok {
				return
			}
			idx, err := strconv.Atoi(strObj.String())
			if err != nil || idx < 0 || idx >= len(tabla.Datos) {
				return
			}
			if !tabla.Datos[idx].Activo {
				etiqueta.AddCSSClass("obrero-inactivo")
			}
		})
	}
}

// ponerCuit escribe el CUIT dentro del widget Cuit. La librería no expone un
// Set vacío (SetCuit ignora los textos que no tienen formato), así que se
// llega al GtkEntry interno del Box. Aprovecha para normalizar el valor:
// en la base puede estar guardado sin guiones.
func ponerCuit(c *entradas.Cuit, valor string) {
	entry := entryDeCuit(c)
	if entry == nil {
		return
	}
	entry.SetText(formatearCuit(valor))
}

// entryDeCuit recorre los hijos del Box del widget Cuit hasta encontrar el
// GtkEntry donde se escribe.
func entryDeCuit(c *entradas.Cuit) *gtk.Entry {
	base := gtk.BaseWidget(c.Box)
	if base == nil {
		return nil
	}
	for child := base.FirstChild(); child != nil; {
		if entry, ok := child.(*gtk.Entry); ok {
			return entry
		}
		child = gtk.BaseWidget(child).NextSibling()
	}
	return nil
}

// formatearCuit deja el CUIT con el formato XX-XXXXXXXX-X. Si el texto viene
// vacío devuelve vacío, y si trae más de 11 dígitos los recorta.
func formatearCuit(texto string) string {
	digitos := ""
	for _, r := range texto {
		if r >= '0' && r <= '9' {
			digitos += string(r)
		}
	}
	if len(digitos) > 11 {
		digitos = digitos[:11]
	}
	var b strings.Builder
	for i, r := range digitos {
		if i == 2 || i == 10 {
			b.WriteRune('-')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// recargarObreros vuelve a leer el padrón desde la base de datos y refresca
// el contenido de la tabla genérica.
func recargarObreros(win *gtk.Window, tabla *entradas.MiTabla[modelos.Obrero]) {
	lista, err := dbObreros.ListarObreros()
	if err != nil {
		mostrarErrorObreros(win, "Error de Conexión",
			fmt.Sprintf("No se pudo obtener la lista de obreros, el error es: %v", err))
		return
	}
	tabla.Datos = lista
	tabla.Store.Splice(0, tabla.Store.NItems(), nil)
	for i := range lista {
		tabla.Store.Append(strconv.Itoa(i))
	}
}

// mostrarErrorObreros muestra un diálogo modal de error estándar
func mostrarErrorObreros(win *gtk.Window, titulo, mensaje string) {
	dialog := gtk.NewMessageDialog(
		win,
		gtk.DialogModal,
		gtk.MessageError,
		gtk.ButtonsOK,
	)
	dialog.SetTitle(titulo)
	dialog.SetObjectProperty("text", mensaje)
	dialog.SetIconName("dialog-error")
	dialog.ConnectResponse(func(r int) {
		dialog.Destroy()
	})
	dialog.Present()
}
