package pantallas

import (
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

func ConfigurarMenu(app *gtk.Application, win *gtk.ApplicationWindow, contenedor *gtk.Box, usuarioUM int) {
	menubar := gio.NewMenu()

	mnuArchivo := gio.NewMenu()
	mnuArchivo.Append("Backup...", "win.backup")
	menubar.AppendSubmenu("Archivo", mnuArchivo)

	mnuEgreso := gio.NewMenu()
	mnuEgreso.Append("Cooperativa", "win.cooperativa")
	mnuEgreso.Append("Gastos Varios", "win.gastosVarios")
	mnuEgreso.Append("Impuestos", "win.impuestos")
	mnuEgreso.Append("Contador", "win.contador")
	mnuEgreso.Append("Trabajos Semanal", "win.trabajos")

	menubar.AppendSubmenu("Egreso", mnuEgreso)

	mnuInforme := gio.NewMenu()
	mnuInforme.Append("Por Empleado", "win.informePorEmpleado")
	menubar.AppendSubmenu("Informe", mnuInforme)

	accionElectrica := gio.NewSimpleAction("cooperativa", nil)
	accionElectrica.ConnectActivate(func(parameter *glib.Variant) {
		limpiarContenedor(contenedor)
		NewCooperativa(contenedor, &win.Window, usuarioUM)
	})
	win.AddAction(accionElectrica)

	accionBackup := gio.NewSimpleAction("backup", nil)
	accionBackup.ConnectActivate(func(_ *glib.Variant) {
		MostrarBackup(win)
	})
	win.AddAction(accionBackup)

	accionGastosVarios := gio.NewSimpleAction("gastosVarios", nil)
	accionGastosVarios.ConnectActivate(func(_ *glib.Variant) {
		limpiarContenedor(contenedor)
		NewGastosVarios(contenedor, &win.Window, usuarioUM)
	})
	win.AddAction(accionGastosVarios)

	accionImpuestos := gio.NewSimpleAction("impuestos", nil)
	accionImpuestos.ConnectActivate(func(_ *glib.Variant) {
		limpiarContenedor(contenedor)
		NewImpuestos(contenedor, &win.Window, usuarioUM)
	})
	win.AddAction(accionImpuestos)

	accionContador := gio.NewSimpleAction("contador", nil)
	accionContador.ConnectActivate(func(_ *glib.Variant) {
		limpiarContenedor(contenedor)
		NewContador(contenedor, &win.Window, usuarioUM)
	})
	win.AddAction(accionContador)

	accionTrabajos := gio.NewSimpleAction("trabajos", nil)
	accionTrabajos.ConnectActivate(func(_ *glib.Variant) {
		limpiarContenedor(contenedor)
		NewTrabajos(contenedor, &win.Window, usuarioUM)
	})
	win.AddAction(accionTrabajos)

	accionInformePorEmpleado := gio.NewSimpleAction("informePorEmpleado", nil)
	accionInformePorEmpleado.ConnectActivate(func(_ *glib.Variant) {
		limpiarContenedor(contenedor)
		NewInformes(contenedor, &win.Window, usuarioUM)
	})
	win.AddAction(accionInformePorEmpleado)

	mnuHerramientas := gio.NewMenu()

	mnuHerramientas.Append("Usuarios", "win.usuarios")
	mnuHerramientas.Append("Cuentas", "win.cuentas")
	mnuHerramientas.Append("Tarifas", "win.tarifas")
	mnuHerramientas.Append("Obreros", "win.obreros")
	menubar.AppendSubmenu("Herramientas", mnuHerramientas)

	accionUsuarios := gio.NewSimpleAction("usuarios", nil)
	accionUsuarios.ConnectActivate(func(_ *glib.Variant) {
		limpiarContenedor(contenedor)
		Usuarios(contenedor, &win.Window, usuarioUM) // Pasamos el contenedor y el ID del usuario para que sepa dónde mostrar su contenido
	})
	win.AddAction(accionUsuarios)

	accionCuentas := gio.NewSimpleAction("cuentas", nil)
	accionCuentas.ConnectActivate(func(_ *glib.Variant) {
		limpiarContenedor(contenedor)
		NewCuentas(contenedor, &win.Window, usuarioUM) // Pasamos el contenedor y el ID del usuario para que sepa dónde mostrar su contenido
	})
	win.AddAction(accionCuentas)

	accionTarifas := gio.NewSimpleAction("tarifas", nil)
	accionTarifas.ConnectActivate(func(_ *glib.Variant) {
		limpiarContenedor(contenedor)
		NewTarifas(contenedor, &win.Window, usuarioUM)
	})
	win.AddAction(accionTarifas)

	accionObreros := gio.NewSimpleAction("obreros", nil)
	accionObreros.ConnectActivate(func(_ *glib.Variant) {
		limpiarContenedor(contenedor)
		NewObreros(contenedor, &win.Window, usuarioUM)
	})
	win.AddAction(accionObreros)

	app.SetMenubar(menubar)

	// Mostrar la barra de menú en la ventana
	win.SetShowMenubar(true)
}

func limpiarContenedor(contenedor *gtk.Box) {
	for child := contenedor.FirstChild(); child != nil; child = contenedor.FirstChild() {
		contenedor.Remove(child)
	}
}
