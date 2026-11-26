package pantallas

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"finca/db"
	"finca/modelos"

	"github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/joseamadeo/appgtk/entradas"
)

var dbGastosVarios, _ = db.NewDBGastosVarios()

// globalGastos mantiene las filas que muestra la tabla, leídas desde la base
// (ver llenarTablaGastos). Los pagos vienen anidados en cada gasto.
var globalGastos []*modelos.Gasto

// indiceCeldaGasto obtiene el índice del registro que muestra una celda del
// ColumnView. El modelo es un ListStore de StringObject con el índice.
func indiceCeldaGasto(cell *gtk.ColumnViewCell) (int, bool) {
	item := cell.Item()
	if item == nil {
		return 0, false
	}
	strObj, ok := item.Cast().(*gtk.StringObject)
	if !ok {
		return 0, false
	}
	var idx int
	if _, err := fmt.Sscanf(strObj.String(), "%d", &idx); err != nil {
		return 0, false
	}
	if idx < 0 || idx >= len(globalGastos) {
		return 0, false
	}
	return idx, true
}

// crearFabricaGasto arma la fábrica de celdas para cada columna de la tabla.
func crearFabricaGasto(win *gtk.Window, campo string) *gtk.ListItemFactory {
	factory := gtk.NewSignalListItemFactory()

	// La columna "AccionPagos" no muestra texto: agrega un botón por fila que
	// abre el detalle de los pagos individuales del gasto.
	if campo == "AccionPagos" {
		factory.ConnectSetup(func(obj *glib.Object) {
			cell := obj.Cast().(*gtk.ColumnViewCell)
			btn := gtk.NewButtonWithLabel("Ver")
			btn.SetHAlign(gtk.AlignCenter)
			btn.ConnectClicked(func() {
				if idx, ok := indiceCeldaGasto(cell); ok {
					mostrarPagosGasto(win, globalGastos[idx])
				}
			})
			cell.SetChild(btn)
		})

		factory.ConnectBind(func(obj *glib.Object) {
			cell := obj.Cast().(*gtk.ColumnViewCell)
			child := cell.Child()
			btn, ok := child.(*gtk.Button)
			if !ok {
				return
			}
			idx, ok := indiceCeldaGasto(cell)
			if !ok {
				return
			}
			g := globalGastos[idx]
			if g.CantidadPagos() > 0 {
				btn.SetLabel(fmt.Sprintf("Ver (%d)", g.CantidadPagos()))
				btn.SetSensitive(true)
			} else {
				btn.SetLabel("Sin pagos")
				btn.SetSensitive(false)
			}
		})

		return &factory.ListItemFactory
	}

	factory.ConnectSetup(func(obj *glib.Object) {
		cell := obj.Cast().(*gtk.ColumnViewCell)
		label := gtk.NewLabel("")

		switch campo {
		case "Cantidad", "Importe", "ImportePago", "Saldo":
			// Las columnas numéricas se alinean a la derecha.
			label.SetXAlign(1)
			label.SetHExpand(true)
		case "Cuenta", "Fecha":
			// Códigos y fechas se muestran centrados.
			label.SetXAlign(0.5)
			label.SetHExpand(true)
		case "NombreCuenta":
			// El nombre se lee de izquierda a derecha y ocupa el ancho que
			// la columna expandible le asigne.
			label.SetXAlign(0)
			label.SetHExpand(true)
		default:
			label.SetXAlign(0)
		}

		cell.SetChild(label)
	})

	factory.ConnectBind(func(obj *glib.Object) {
		cell := obj.Cast().(*gtk.ColumnViewCell)
		idx, ok := indiceCeldaGasto(cell)
		if !ok {
			return
		}

		g := globalGastos[idx]
		child := cell.Child()
		label, ok := child.(*gtk.Label)
		if !ok {
			return
		}

		switch campo {
		case "Cuenta":
			label.SetText(g.Cuenta)
		case "NombreCuenta":
			// El nombre viene de la tabla cuentas (JOIN en ListarGastos).
			// Si la cuenta no está en el plan, se muestra el número.
			nombre := g.NombreCuenta
			if nombre == "" {
				nombre = g.Cuenta
			}
			label.SetText(nombre)
		case "Fecha":
			label.SetText(g.Fecha)
		case "Cantidad":
			label.SetText(formatearMoneda(g.Cantidad))
		case "Importe":
			label.SetText(formatearMoneda(g.Importe))
		case "ImportePago":
			label.SetText(formatearMoneda(g.ImportePago()))
		case "Saldo":
			label.SetText(formatearMoneda(g.Saldo()))
		case "Trabajo":
			label.SetText(g.Trabajo)
		case "Observacion":
			label.SetText(g.Observacion)
		}
	})

	return &factory.ListItemFactory
}

// llenarTablaGastos vuelve a leer los gastos (y sus pagos) desde la base y
// carga las filas en el ColumnView.
func llenarTablaGastos(win *gtk.Window, store *gio.ListStore) {
	if dbGastosVarios == nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			"No se pudo conectar con la base de datos.")
		return
	}

	gastos, err := dbGastosVarios.ListarGastos()
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudieron obtener los gastos: %v", err))
		return
	}

	globalGastos = make([]*modelos.Gasto, len(gastos))
	for i := range gastos {
		globalGastos[i] = &gastos[i]
	}

	store.RemoveAll()
	for i := range globalGastos {
		strObj := gtk.NewStringObject(strconv.Itoa(i))
		store.Append(glib.BaseObject(strObj))
	}
}

// mostrarPagosGasto abre un diálogo con el detalle de los pagos individuales
// de un gasto y su saldo.
func mostrarPagosGasto(win *gtk.Window, g *modelos.Gasto) {
	dialog := gtk.NewWindow()
	dialog.SetApplication(win.Application())
	dialog.SetTitle("Pagos del gasto")
	dialog.SetModal(true)
	dialog.SetTransientFor(win)
	dialog.SetDefaultSize(460, 320)

	box := gtk.NewBox(gtk.OrientationVertical, 8)
	box.SetMarginTop(15)
	box.SetMarginBottom(15)
	box.SetMarginStart(15)
	box.SetMarginEnd(15)
	dialog.SetChild(box)

	encabezado := gtk.NewLabel(fmt.Sprintf("Cuenta: %s | Fecha: %s", g.Cuenta, g.Fecha))
	encabezado.SetXAlign(0)
	box.Append(encabezado)

	if len(g.Pagos) == 0 {
		box.Append(gtk.NewLabel("Este gasto no tiene pagos registrados."))
	} else {
		grid := gtk.NewGrid()
		grid.SetColumnSpacing(25)
		grid.SetRowSpacing(4)

		fechaHdr := gtk.NewLabel("")
		fechaHdr.SetMarkup("<b>Fecha</b>")
		fechaHdr.SetXAlign(0)
		importeHdr := gtk.NewLabel("")
		importeHdr.SetMarkup("<b>Importe</b>")
		importeHdr.SetXAlign(1)
		grid.Attach(fechaHdr, 0, 0, 1, 1)
		grid.Attach(importeHdr, 1, 0, 1, 1)

		for i, p := range g.Pagos {
			lblFecha := gtk.NewLabel(p.Fecha)
			lblFecha.SetXAlign(0)
			lblImporte := gtk.NewLabel("$ " + formatearMoneda(p.Importe))
			lblImporte.SetXAlign(1)
			grid.Attach(lblFecha, 0, i+1, 1, 1)
			grid.Attach(lblImporte, 1, i+1, 1, 1)
		}
		box.Append(grid)
	}

	box.Append(gtk.NewSeparator(gtk.OrientationHorizontal))

	resumen := gtk.NewLabel(fmt.Sprintf(
		"Importe gasto: $ %s    Total pagado: $ %s    Saldo: $ %s",
		formatearMoneda(g.Importe), formatearMoneda(g.ImportePago()),
		formatearMoneda(g.Saldo())))
	resumen.SetXAlign(0)
	box.Append(resumen)

	btnCerrar := gtk.NewButtonWithLabel("Cerrar")
	btnCerrar.SetHAlign(gtk.AlignCenter)
	btnCerrar.ConnectClicked(func() {
		dialog.Destroy()
	})
	box.Append(btnCerrar)

	dialog.Present()
}

// TabPagosGasto representa la pestaña de Pagos de la pantalla Gastos Varios.
// Permite registrar uno o varios pagos sobre el gasto seleccionado.
type TabPagosGasto struct {
	Contenedor  *gtk.Box
	ComboGastos *gtk.DropDown
	EntryFecha  *entradas.Fecha
	EntryMonto  *entradas.Numerico
	BtnGuardar  *gtk.Button

	// gastosCombo mantiene, en el mismo orden que el DropDown, los gastos con
	// saldo pendiente. El índice seleccionado permite recuperar el gasto que
	// recibe el pago.
	gastosCombo []*modelos.Gasto
	win         *gtk.Window
	usuarioUM   int

	// AlRegistrarPago se invoca después de agregar un pago para que la tabla
	// principal vuelva a dibujarse.
	AlRegistrarPago func()
}

// NuevoTabPagosGasto construye la capa de presentación de la pestaña Pagos.
func NuevoTabPagosGasto(win *gtk.Window, usuarioUM int) *TabPagosGasto {
	t := &TabPagosGasto{win: win, usuarioUM: usuarioUM}

	// Contenedor vertical principal.
	t.Contenedor = gtk.NewBox(gtk.OrientationVertical, 15)
	t.Contenedor.SetMarginTop(20)
	t.Contenedor.SetMarginBottom(20)
	t.Contenedor.SetMarginStart(20)
	t.Contenedor.SetMarginEnd(20)

	// Grilla del formulario de pago.
	grid := gtk.NewGrid()
	grid.SetRowSpacing(12)
	grid.SetColumnSpacing(15)
	t.Contenedor.Append(grid)

	// Fila 0: Selección del gasto.
	lblGasto := gtk.NewLabel("Seleccionar Gasto:")
	lblGasto.SetHAlign(gtk.AlignEnd)
	t.ComboGastos = gtk.NewDropDownFromStrings(nil)
	grid.Attach(lblGasto, 0, 0, 1, 1)
	grid.Attach(t.ComboGastos, 1, 0, 1, 1)

	// Fila 1: Fecha de pago.
	lblFecha := gtk.NewLabel("Fecha de Pago:")
	lblFecha.SetHAlign(gtk.AlignEnd)
	t.EntryFecha = entradas.NewFecha()
	grid.Attach(lblFecha, 0, 1, 1, 1)
	grid.Attach(t.EntryFecha, 1, 1, 1, 1)

	// Fila 2: Monto del pago.
	lblMonto := gtk.NewLabel("Monto a Cargar ($):")
	lblMonto.SetHAlign(gtk.AlignEnd)
	t.EntryMonto = entradas.NewNumerico("#.###,00")
	grid.Attach(lblMonto, 0, 2, 1, 1)
	grid.Attach(t.EntryMonto.Object(), 1, 2, 1, 1)

	// Botón de acción.
	t.BtnGuardar = gtk.NewButtonWithLabel("Registrar Pago en Gasto")
	t.BtnGuardar.SetHAlign(gtk.AlignCenter)
	t.BtnGuardar.AddCSSClass("suggested-action")
	t.Contenedor.Append(t.BtnGuardar)

	t.BtnGuardar.ConnectClicked(func() { t.ProcesarEnvioPago() })

	// Al cambiar el gasto seleccionado se cargan su fecha y el saldo.
	glib.BaseObject(t.ComboGastos).NotifyProperty("selected-item", func() {
		t.cargarDatosGastoSeleccionado()
	})

	// Cargar los gastos con saldo pendiente.
	t.actualizarComboGastos()

	return t
}

// actualizarComboGastos llena el combo con los gastos que todavía tengan saldo
// pendiente.
func (t *TabPagosGasto) actualizarComboGastos() {
	t.gastosCombo = t.gastosCombo[:0]
	var opciones []string

	for i := range globalGastos {
		g := globalGastos[i]
		// Solo se ofrecen gastos con saldo pendiente. Se usa una tolerancia
		// de medio centavo para evitar diferencias de redondeo.
		if g.Saldo() <= 0.005 {
			continue
		}
		t.gastosCombo = append(t.gastosCombo, g)
		opciones = append(opciones, fmt.Sprintf("%s - %s - $ %s",
			g.Fecha, g.Cuenta, formatearMoneda(g.Saldo())))
	}

	t.ComboGastos.SetModel(gtk.NewStringList(opciones))
	if len(opciones) > 0 {
		t.ComboGastos.SetSelected(0)
		t.cargarDatosGastoSeleccionado()
	} else {
		t.ComboGastos.SetSelected(gtk.InvalidListPosition)
		// Sin gastos pendientes se limpia el monto para no dejar un valor
		// viejo en el formulario.
		t.EntryMonto.SetText("")
	}
}

// cargarDatosGastoSeleccionado completa la fecha de pago con la fecha del
// gasto y el monto con su saldo pendiente.
func (t *TabPagosGasto) cargarDatosGastoSeleccionado() {
	idx := int(t.ComboGastos.Selected())
	if idx < 0 || idx >= len(t.gastosCombo) {
		return
	}

	g := t.gastosCombo[idx]

	// Fecha de pago: la fecha del gasto seleccionado, igual que el monto
	// se pre-carga con el saldo pendiente.
	_ = t.EntryFecha.SetFecha(g.Fecha)

	// Monto: saldo del gasto (importe menos pagos realizados).
	// SetText espera el decimal con coma, porque interpreta el punto como
	// separador de miles.
	saldo := strings.ReplaceAll(fmt.Sprintf("%.2f", g.Saldo()), ".", ",")
	t.EntryMonto.SetText(saldo)
}

// ProcesarEnvioPago valida los datos y agrega el pago al gasto seleccionado.
func (t *TabPagosGasto) ProcesarEnvioPago() {
	idx := int(t.ComboGastos.Selected())
	if idx < 0 || idx >= len(t.gastosCombo) {
		mostrarErrorCooperativa(t.win, "Faltan datos",
			"Seleccione el gasto al que corresponde el pago.")
		return
	}

	fecha, err := t.EntryFecha.GetFecha()
	if err != nil {
		mostrarErrorCooperativa(t.win, "Fecha inválida",
			"Ingrese una fecha de pago válida.")
		return
	}

	monto, err := strconv.ParseFloat(t.EntryMonto.FormatoDB(), 64)
	if err != nil || monto <= 0 {
		mostrarErrorCooperativa(t.win, "Importe inválido",
			"Ingrese un monto de pago mayor a cero.")
		return
	}

	gasto := t.gastosCombo[idx]
	if monto > gasto.Saldo()+0.005 {
		mostrarErrorCooperativa(t.win, "Importe inválido",
			fmt.Sprintf("El monto supera el saldo pendiente del gasto: $ %s.",
				formatearMoneda(gasto.Saldo())))
		return
	}

	// Insertar el pago en la base: la tabla toma la constante 2 y el
	// idRegistro el id del gasto (ver db/gastosVarios.go).
	if dbGastosVarios == nil {
		mostrarErrorCooperativa(t.win, "Error de conexión",
			"No se pudo conectar con la base de datos.")
		return
	}
	if err := dbGastosVarios.AgregarPagoGasto(modelos.PagoGasto{
		IdRegistro: gasto.Id,
		Fecha:      fecha.Format("02/01/2006"),
		Importe:    monto,
		UsuarioUM:  t.usuarioUM,
	}); err != nil {
		mostrarErrorCooperativa(t.win, "Error al guardar",
			fmt.Sprintf("No se pudo registrar el pago: %v", err))
		return
	}

	// Refrescar primero la tabla principal, que vuelve a leer gastos y pagos
	// desde la base, y después el combo, que se arma sobre globalGastos ya
	// actualizado (así el saldo del gasto recién pagado queda bien).
	if t.AlRegistrarPago != nil {
		t.AlRegistrarPago()
	}
	t.actualizarComboGastos()
}

// NewGastosVarios muestra la pantalla de Gastos Varios.
func NewGastosVarios(contenedor *gtk.Box, win *gtk.Window, usuarioUM int) {
	store := gio.NewListStore(glib.TypeObject)
	sel := gtk.NewSingleSelection(store)
	sel.SetAutoselect(false)
	sel.SetCanUnselect(true)
	sel.SetSelected(gtk.InvalidListPosition)

	tabla := gtk.NewColumnView(sel)
	tabla.SetShowColumnSeparators(true)
	tabla.SetShowRowSeparators(true)

	// 1. Definición de las columnas de la tabla.
	type ColumnaConfig struct {
		Titulo string
		Campo  string
		Expand bool
	}
	columnas := []ColumnaConfig{
		{"Fecha", "Fecha", false},
		{"Cuenta", "Cuenta", false},
		{"Nombre Cuenta", "NombreCuenta", true},
		{"Cantidad", "Cantidad", false},
		{"Importe", "Importe", false},
		{"Importe Pago", "ImportePago", false},
		{"Saldo", "Saldo", false},
		{"Pagos", "AccionPagos", false},
		{"Trabajo", "Trabajo", true},
		{"Observación", "Observacion", true},
	}

	for _, c := range columnas {
		col := gtk.NewColumnViewColumn(c.Titulo, crearFabricaGasto(win, c.Campo))
		col.SetExpand(c.Expand)
		col.SetResizable(true)
		tabla.AppendColumn(col)
	}

	// GTK no expone una API pública para alinear el título de una columna, por
	// eso se recorre el widget interno de la cabecera y se centran los títulos.
	if header := tabla.FirstChild(); header != nil {
		headerWidget := gtk.BaseWidget(header)
		for titulo := headerWidget.FirstChild(); titulo != nil; {
			if label := primeraEtiqueta(titulo); label != nil {
				label.SetXAlign(0.5)
				label.SetHExpand(true)
			}
			titulo = gtk.BaseWidget(titulo).NextSibling()
		}
	}

	llenarTablaGastos(win, store)

	scroll := gtk.NewScrolledWindow()
	scroll.SetChild(tabla)
	scroll.SetVExpand(true)

	// 2. Título de la pantalla.
	lblTitulo := gtk.NewLabel("")
	lblTitulo.SetMarkup("<b>Gastos Varios</b>")
	lblTitulo.SetXAlign(0)
	lblTitulo.SetMarginStart(5)

	// 3. Resumen de la tabla.
	lblResumen := gtk.NewLabel("")
	lblResumen.SetXAlign(0)
	lblResumen.SetMarginStart(5)
	lblResumen.AddCSSClass("text-primary")

	actualizarResumen := func() {
		var total, pagado float64
		for _, g := range globalGastos {
			total += g.Importe
			pagado += g.ImportePago()
		}
		lblResumen.SetText(fmt.Sprintf(
			"Gastos cargados: %d    Total: $ %s    Pagado: $ %s    Saldo: $ %s",
			len(globalGastos), formatearMoneda(total),
			formatearMoneda(pagado), formatearMoneda(total-pagado)))
	}
	actualizarResumen()

	// 4. Pestaña de Pagos.
	tabPagos := NuevoTabPagosGasto(win, usuarioUM)
	tabPagos.AlRegistrarPago = func() {
		// Volver a leer los pagos para reflejar el importe acumulado y la
		// cantidad de pagos en la tabla principal.
		llenarTablaGastos(win, store)
		actualizarResumen()
	}

	// 5. Formulario de alta.
	grid := gtk.NewGrid()
	grid.SetRowSpacing(10)
	grid.SetColumnSpacing(10)

	// Las etiquetas se alinean a la derecha para que queden pegadas a sus
	// controles y las columnas de la grilla queden parejas.
	etiqueta := func(texto string) *gtk.Label {
		lbl := gtk.NewLabel(texto)
		lbl.SetHAlign(gtk.AlignEnd)
		return lbl
	}

	// Combo de cuentas contables imputables.
	var opciones []string
	cuentas, err := dbCuentas.ListaCuentas()
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudieron obtener las cuentas: %v", err))
	} else {
		for _, c := range cuentas {
			// Solo las cuentas de Gastos Varios (1-05-...). Se omite la
			// cuenta de rubro (imputable = 0), que es solo un encabezado.
			if !strings.HasPrefix(c.Numero, "1-05-") || !c.Imputable {
				continue
			}
			opciones = append(opciones, fmt.Sprintf("%s - %s", c.Numero, c.Nombre))
		}
	}
	dropdown := gtk.NewDropDownFromStrings(opciones)
	dropdown.SetHExpand(true)

	txtFecha := entradas.NewFecha()
	_ = txtFecha.SetFecha(time.Now().Format("02/01/2006"))

	txtCantidad := entradas.NewNumerico("#.###,00")
	txtImporte := entradas.NewNumerico("#.###,00")

	txtTrabajo := gtk.NewEntry()
	txtTrabajo.SetPlaceholderText("Trabajo / destino")
	txtTrabajo.SetHExpand(true)

	txtObservacion := gtk.NewEntry()
	txtObservacion.SetPlaceholderText("Observaciones")
	txtObservacion.SetHExpand(true)

	grid.Attach(etiqueta("Cuenta:"), 0, 0, 1, 1)
	grid.Attach(dropdown, 1, 0, 1, 1)
	grid.Attach(etiqueta("Fecha:"), 2, 0, 1, 1)
	grid.Attach(txtFecha, 3, 0, 1, 1)

	grid.Attach(etiqueta("Cantidad:"), 0, 1, 1, 1)
	grid.Attach(txtCantidad.Object(), 1, 1, 1, 1)
	grid.Attach(etiqueta("Importe:"), 2, 1, 1, 1)
	grid.Attach(txtImporte.Object(), 3, 1, 1, 1)

	grid.Attach(etiqueta("Trabajo:"), 0, 2, 1, 1)
	grid.Attach(txtTrabajo, 1, 2, 3, 1)

	grid.Attach(etiqueta("Observación:"), 0, 3, 1, 1)
	grid.Attach(txtObservacion, 1, 3, 3, 1)

	cmdAgregar := gtk.NewButtonWithLabel("Agregar Gasto")
	cmdAgregar.SetHAlign(gtk.AlignCenter)
	cmdAgregar.AddCSSClass("suggested-action")

	formBox := gtk.NewBox(gtk.OrientationVertical, 10)
	formBox.SetMarginTop(10)
	formBox.SetMarginBottom(10)
	formBox.SetMarginStart(10)
	formBox.SetMarginEnd(10)
	formBox.Append(grid)
	formBox.Append(cmdAgregar)

	// 6. Notebook con las dos pestañas, igual que Cooperativa.
	notebook := gtk.NewNotebook()
	notebook.AppendPage(formBox, gtk.NewLabel("Nuevo Gasto"))
	notebook.AppendPage(tabPagos.Contenedor, gtk.NewLabel("Pagos"))

	// 7. Contenedor principal de la pantalla.
	vbox := gtk.NewBox(gtk.OrientationVertical, 10)
	vbox.SetMarginTop(10)
	vbox.SetMarginBottom(10)
	vbox.SetMarginStart(10)
	vbox.SetMarginEnd(10)
	vbox.Append(lblTitulo)
	vbox.Append(scroll)
	vbox.Append(lblResumen)
	vbox.Append(notebook)
	contenedor.Append(vbox)

	// 8. Evento del botón Agregar: inserta el gasto en la tabla gastos.
	cmdAgregar.ConnectClicked(func() {
		fecha, err := txtFecha.GetFecha()
		if err != nil {
			mostrarErrorCooperativa(win, "Fecha inválida",
				"Ingrese una fecha válida en formato DD/MM/AAAA.")
			return
		}

		cantidad := 0.0
		if texto := strings.TrimSpace(txtCantidad.FormatoDB()); texto != "" {
			cantidad, err = strconv.ParseFloat(texto, 64)
			if err != nil {
				mostrarErrorCooperativa(win, "Cantidad inválida",
					"Ingrese una cantidad válida.")
				return
			}
		}

		importe, err := strconv.ParseFloat(txtImporte.FormatoDB(), 64)
		if err != nil || importe <= 0 {
			mostrarErrorCooperativa(win, "Importe inválido",
				"Ingrese un importe mayor a cero.")
			return
		}

		var cuenta string
		if selected := dropdown.SelectedItem(); selected != nil {
			if strObj, ok := selected.Cast().(*gtk.StringObject); ok {
				texto := strObj.String()
				if idx := strings.Index(texto, " - "); idx != -1 {
					cuenta = texto[:idx]
				} else {
					cuenta = texto
				}
			}
		}
		if cuenta == "" {
			mostrarErrorCooperativa(win, "Faltan datos",
				"Seleccione la cuenta del gasto.")
			return
		}

		if dbGastosVarios == nil {
			mostrarErrorCooperativa(win, "Error de conexión",
				"No se pudo conectar con la base de datos.")
			return
		}

		if _, errInsert := dbGastosVarios.AgregarGasto(modelos.Gasto{
			Cuenta:      cuenta,
			Fecha:       fecha.Format("02/01/2006"),
			Cantidad:    cantidad,
			Importe:     importe,
			Trabajo:     strings.TrimSpace(txtTrabajo.Text()),
			Observacion: strings.TrimSpace(txtObservacion.Text()),
			UsuarioUM:   usuarioUM,
		}); errInsert != nil {
			mostrarErrorCooperativa(win, "Error al guardar",
				fmt.Sprintf("No se pudo registrar el gasto: %v", errInsert))
			return
		}

		// Volver a leer la tabla desde la base y refrescar el resumen.
		llenarTablaGastos(win, store)
		actualizarResumen()
		// El nuevo gasto pasa a estar disponible en la pestaña Pagos.
		tabPagos.actualizarComboGastos()

		// Limpiar el formulario para el próximo gasto.
		txtCantidad.SetText("")
		txtImporte.SetText("")
		txtTrabajo.SetText("")
		txtObservacion.SetText("")
		_ = txtFecha.SetFecha(time.Now().Format("02/01/2006"))
	})
}
