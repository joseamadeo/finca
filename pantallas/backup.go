package pantallas

import (
	"os"
	"strings"

	"finca/db"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

// MostrarBackup abre el diálogo para generar un volcado de la base. El destino
// inicial es la carpeta desde la que se ejecuta la aplicación, pero el usuario
// puede elegir otra carpeta.
func MostrarBackup(win *gtk.ApplicationWindow) {
	carpetaInicial := db.RutaBackupPorDefecto()

	dialog := gtk.NewDialogWithFlags("Backup de la base de datos", &win.Window, gtk.DialogModal)
	dialog.SetDefaultSize(560, -1)

	area := dialog.ContentArea()
	area.SetSpacing(8)
	area.SetMarginStart(16)
	area.SetMarginEnd(16)
	area.SetMarginTop(16)
	area.SetMarginBottom(12)

	descripcion := gtk.NewLabel("Se generará un archivo .sql con la estructura y los datos de la base 'finca'.")
	descripcion.SetHAlign(gtk.AlignStart)
	descripcion.SetWrap(true)
	area.Append(descripcion)

	tituloCarpeta := gtk.NewLabel("Carpeta de destino:")
	tituloCarpeta.SetHAlign(gtk.AlignStart)
	tituloCarpeta.SetMarginTop(6)
	area.Append(tituloCarpeta)

	entradaCarpeta := gtk.NewEntry()
	entradaCarpeta.SetText(carpetaInicial)
	entradaCarpeta.SetHExpand(true)

	botonCarpeta := gtk.NewButtonWithLabel("Seleccionar carpeta...")
	filaCarpeta := gtk.NewBox(gtk.OrientationHorizontal, 8)
	filaCarpeta.Append(entradaCarpeta)
	filaCarpeta.Append(botonCarpeta)
	area.Append(filaCarpeta)

	detalle := gtk.NewLabel("Por defecto se guarda en la carpeta de ejecución de la aplicación. El nombre del archivo se genera con la fecha y hora.")
	detalle.SetHAlign(gtk.AlignStart)
	detalle.SetWrap(true)
	detalle.SetMarginTop(4)
	area.Append(detalle)

	estado := gtk.NewLabel("")
	estado.SetHAlign(gtk.AlignStart)
	estado.SetWrap(true)
	estado.SetMarginTop(8)
	area.Append(estado)

	botonCarpeta.ConnectClicked(func() {
		inicio := strings.TrimSpace(entradaCarpeta.Text())
		if inicio == "" {
			inicio = carpetaInicial
		}
		if info, err := os.Stat(inicio); err != nil || !info.IsDir() {
			inicio = carpetaInicial
		}

		selector := gtk.NewFileChooserNative(
			"Seleccionar carpeta de backup",
			&win.Window,
			gtk.FileChooserActionSelectFolder,
			"Seleccionar",
			"Cancelar",
		)
		selector.SetCurrentFolder(gio.NewFileForPath(inicio))
		selector.ConnectResponse(func(respuesta int) {
			defer selector.Destroy()
			if respuesta != int(gtk.ResponseAccept) {
				return
			}
			if archivo := selector.File(); archivo != nil {
				if ruta := archivo.Path(); ruta != "" {
					entradaCarpeta.SetText(ruta)
				}
			}
		})
		selector.Show()
	})

	dialog.AddButton("Cancelar", int(gtk.ResponseCancel))
	dialog.AddButton("Crear backup", int(gtk.ResponseAccept))

	enCurso := false
	dialog.ConnectResponse(func(respuesta int) {
		if respuesta != int(gtk.ResponseAccept) {
			dialog.Destroy()
			return
		}
		if enCurso {
			return
		}

		carpeta := strings.TrimSpace(entradaCarpeta.Text())
		if carpeta == "" {
			carpeta = carpetaInicial
		}

		enCurso = true
		estado.SetText("Generando backup, espere...")
		entradaCarpeta.SetSensitive(false)
		botonCarpeta.SetSensitive(false)

		go func() {
			ruta, err := db.CrearBackup(carpeta)
			glib.IdleAdd(func() {
				enCurso = false
				entradaCarpeta.SetSensitive(true)
				botonCarpeta.SetSensitive(true)

				if err != nil {
					estado.SetText("No se pudo crear el backup.")
					mostrarMensajeBackup(&win.Window, "Error al crear backup", err.Error(), gtk.MessageError)
					return
				}

				estado.SetText("Backup creado correctamente.")
				mostrarMensajeBackup(&win.Window, "Backup creado", "El archivo se guardó en:\n"+ruta, gtk.MessageInfo)
				dialog.Destroy()
			})
		}()
	})

	dialog.Present()
}

func mostrarMensajeBackup(parent *gtk.Window, titulo, mensaje string, tipo gtk.MessageType) {
	dialogo := gtk.NewMessageDialog(parent, gtk.DialogModal, tipo, gtk.ButtonsOK)
	dialogo.SetTitle(titulo)
	dialogo.SetObjectProperty("text", mensaje)
	dialogo.ConnectResponse(func(int) {
		dialogo.Destroy()
	})
	dialogo.Present()
}
