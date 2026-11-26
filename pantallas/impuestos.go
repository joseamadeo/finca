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

var dbImpuestos, _ = db.NewDBImpuestos()

// globalImpuestos mantiene las filas que muestra la tabla, leídas desde la
// base (ver llenarTablaImpuestos). Los pagos vienen anidados en cada uno.
var globalImpuestos []*modelos.Impuesto

// indiceCeldaImpuesto obtiene el índice del registro que muestra una celda
// del ColumnView. El modelo es un ListStore de StringObject con el índice.
func indiceCeldaImpuesto(cell *gtk.ColumnViewCell) (int, bool) {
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
	if idx < 0 || idx >= len(globalImpuestos) {
		return 0, false
	}
	return idx, true
}

// crearFabricaImpuesto arma la fábrica de celdas para cada columna de la tabla.
func crearFabricaImpuesto(win *gtk.Window, campo string) *gtk.ListItemFactory {
	factory := gtk.NewSignalListItemFactory()

	// La columna "AccionPagos" no muestra texto: agrega un botón por fila que
	// abre el detalle de los pagos individuales del impuesto.
	if campo == "AccionPagos" {
		factory.ConnectSetup(func(obj *glib.Object) {
			cell := obj.Cast().(*gtk.ColumnViewCell)
			btn := gtk.NewButtonWithLabel("Ver")
			btn.SetHAlign(gtk.AlignCenter)
			btn.ConnectClicked(func() {
				if idx, ok := indiceCeldaImpuesto(cell); ok {
					mostrarPagosImpuesto(win, globalImpuestos[idx])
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
			idx, ok := indiceCeldaImpuesto(cell)
			if !ok {
				return
			}
			i := globalImpuestos[idx]
			if i.CantidadPagos() > 0 {
				btn.SetLabel(fmt.Sprintf("Ver (%d)", i.CantidadPagos()))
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
		case "Importe", "ImportePago", "Saldo":
			// Las columnas numéricas se alinean a la derecha.
			label.SetXAlign(1)
			label.SetHExpand(true)
		case "Cuenta", "Fecha", "Periodo":
			// Códigos, fechas y períodos se muestran centrados.
			label.SetXAlign(0.5)
			label.SetHExpand(true)
		default:
			// NombreCuenta y Observación se leen de izquierda a derecha.
			label.SetXAlign(0)
			label.SetHExpand(true)
		}

		cell.SetChild(label)
	})

	factory.ConnectBind(func(obj *glib.Object) {
		cell := obj.Cast().(*gtk.ColumnViewCell)
		idx, ok := indiceCeldaImpuesto(cell)
		if !ok {
			return
		}

		i := globalImpuestos[idx]
		child := cell.Child()
		label, ok := child.(*gtk.Label)
		if !ok {
			return
		}

		switch campo {
		case "Fecha":
			label.SetText(i.Fecha)
		case "Cuenta":
			label.SetText(i.Cuenta)
		case "NombreCuenta":
			// El nombre viene de la tabla cuentas (JOIN en ListarImpuestos).
			// Si la cuenta no está en el plan, se muestra el número.
			nombre := i.NombreCuenta
			if nombre == "" {
				nombre = i.Cuenta
			}
			label.SetText(nombre)
		case "Periodo":
			label.SetText(i.Periodo)
		case "Importe":
			label.SetText(formatearMoneda(i.Importe))
		case "ImportePago":
			label.SetText(formatearMoneda(i.ImportePago()))
		case "Saldo":
			label.SetText(formatearMoneda(i.Saldo()))
		case "Observacion":
			label.SetText(i.Observacion)
		}
	})

	return &factory.ListItemFactory
}

// llenarTablaImpuestos vuelve a leer los impuestos (y sus pagos) desde la
// base y carga las filas en el ColumnView.
func llenarTablaImpuestos(win *gtk.Window, store *gio.ListStore) {
	if dbImpuestos == nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			"No se pudo conectar con la base de datos.")
		return
	}

	impuestos, err := dbImpuestos.ListarImpuestos()
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudieron obtener los impuestos: %v", err))
		return
	}

	globalImpuestos = make([]*modelos.Impuesto, len(impuestos))
	for i := range impuestos {
		globalImpuestos[i] = &impuestos[i]
	}

	store.RemoveAll()
	for i := range globalImpuestos {
		strObj := gtk.NewStringObject(strconv.Itoa(i))
		store.Append(glib.BaseObject(strObj))
	}
}

// mostrarPagosImpuesto abre un diálogo con el detalle de los pagos
// individuales de un impuesto y su saldo.
func mostrarPagosImpuesto(win *gtk.Window, i *modelos.Impuesto) {
	dialog := gtk.NewWindow()
	dialog.SetApplication(win.Application())
	dialog.SetTitle("Pagos del impuesto")
	dialog.SetModal(true)
	dialog.SetTransientFor(win)
	dialog.SetDefaultSize(460, 320)

	box := gtk.NewBox(gtk.OrientationVertical, 8)
	box.SetMarginTop(15)
	box.SetMarginBottom(15)
	box.SetMarginStart(15)
	box.SetMarginEnd(15)
	dialog.SetChild(box)

	encabezado := gtk.NewLabel(fmt.Sprintf(
		"Cuenta: %s | Período: %s | Fecha: %s", i.Cuenta, i.Periodo, i.Fecha))
	encabezado.SetXAlign(0)
	box.Append(encabezado)

	if len(i.Pagos) == 0 {
		box.Append(gtk.NewLabel("Este impuesto no tiene pagos registrados."))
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

		for n, p := range i.Pagos {
			lblFecha := gtk.NewLabel(p.Fecha)
			lblFecha.SetXAlign(0)
			lblImporte := gtk.NewLabel("$ " + formatearMoneda(p.Importe))
			lblImporte.SetXAlign(1)
			grid.Attach(lblFecha, 0, n+1, 1, 1)
			grid.Attach(lblImporte, 1, n+1, 1, 1)
		}
		box.Append(grid)
	}

	box.Append(gtk.NewSeparator(gtk.OrientationHorizontal))

	resumen := gtk.NewLabel(fmt.Sprintf(
		"Importe impuesto: $ %s    Total pagado: $ %s    Saldo: $ %s",
		formatearMoneda(i.Importe), formatearMoneda(i.ImportePago()),
		formatearMoneda(i.Saldo())))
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

// TabPagosImpuesto representa la pestaña de Pagos de la pantalla Impuestos.
// Permite registrar uno o varios pagos sobre el impuesto seleccionado.
type TabPagosImpuesto struct {
	Contenedor *gtk.Box
	ComboImp   *gtk.DropDown
	EntryFecha *entradas.Fecha
	EntryMonto *entradas.Numerico
	BtnGuardar *gtk.Button

	// impuestosCombo mantiene, en el mismo orden que el DropDown, los
	// impuestos con saldo pendiente. El índice seleccionado permite
	// recuperar el impuesto que recibe el pago.
	impuestosCombo []*modelos.Impuesto
	win            *gtk.Window
	usuarioUM      int

	// AlRegistrarPago se invoca después de agregar un pago para que la
	// tabla principal vuelva a dibujarse.
	AlRegistrarPago func()
}

// NuevoTabPagosImpuesto construye la capa de presentación de la pestaña Pagos.
func NuevoTabPagosImpuesto(win *gtk.Window, usuarioUM int) *TabPagosImpuesto {
	t := &TabPagosImpuesto{win: win, usuarioUM: usuarioUM}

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

	// Fila 0: Selección del impuesto.
	lblImpuesto := gtk.NewLabel("Seleccionar Impuesto:")
	lblImpuesto.SetHAlign(gtk.AlignEnd)
	t.ComboImp = gtk.NewDropDownFromStrings(nil)
	grid.Attach(lblImpuesto, 0, 0, 1, 1)
	grid.Attach(t.ComboImp, 1, 0, 1, 1)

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
	t.BtnGuardar = gtk.NewButtonWithLabel("Registrar Pago en Impuesto")
	t.BtnGuardar.SetHAlign(gtk.AlignCenter)
	t.BtnGuardar.AddCSSClass("suggested-action")
	t.Contenedor.Append(t.BtnGuardar)

	t.BtnGuardar.ConnectClicked(func() { t.ProcesarEnvioPago() })

	// Al cambiar el impuesto seleccionado se cargan su fecha y el saldo.
	glib.BaseObject(t.ComboImp).NotifyProperty("selected-item", func() {
		t.cargarDatosImpuestoSeleccionado()
	})

	// Cargar los impuestos con saldo pendiente.
	t.actualizarComboImpuestos()

	return t
}

// actualizarComboImpuestos llena el combo con los impuestos que todavía
// tengan saldo pendiente.
func (t *TabPagosImpuesto) actualizarComboImpuestos() {
	t.impuestosCombo = t.impuestosCombo[:0]
	var opciones []string

	for i := range globalImpuestos {
		imp := globalImpuestos[i]
		// Solo se ofrecen impuestos con saldo pendiente. Se usa una
		// tolerancia de medio centavo para evitar diferencias de redondeo.
		if imp.Saldo() <= 0.005 {
			continue
		}
		t.impuestosCombo = append(t.impuestosCombo, imp)
		opciones = append(opciones, fmt.Sprintf("%s - %s - %s - $ %s",
			imp.Fecha, imp.Cuenta, imp.Periodo, formatearMoneda(imp.Saldo())))
	}

	t.ComboImp.SetModel(gtk.NewStringList(opciones))
	if len(opciones) > 0 {
		t.ComboImp.SetSelected(0)
		t.cargarDatosImpuestoSeleccionado()
	} else {
		t.ComboImp.SetSelected(gtk.InvalidListPosition)
		// Sin impuestos pendientes se limpia el monto para no dejar un
		// valor viejo en el formulario.
		t.EntryMonto.SetText("")
	}
}

// cargarDatosImpuestoSeleccionado completa la fecha de pago con la fecha del
// impuesto y el monto con su saldo pendiente.
func (t *TabPagosImpuesto) cargarDatosImpuestoSeleccionado() {
	idx := int(t.ComboImp.Selected())
	if idx < 0 || idx >= len(t.impuestosCombo) {
		return
	}

	imp := t.impuestosCombo[idx]

	// Fecha de pago: la fecha del impuesto seleccionado, igual que el monto
	// se pre-carga con el saldo pendiente.
	_ = t.EntryFecha.SetFecha(imp.Fecha)

	// Monto: saldo del impuesto (importe menos pagos realizados).
	// SetText espera el decimal con coma, porque interpreta el punto como
	// separador de miles.
	saldo := strings.ReplaceAll(fmt.Sprintf("%.2f", imp.Saldo()), ".", ",")
	t.EntryMonto.SetText(saldo)
}

// ProcesarEnvioPago valida los datos y agrega el pago al impuesto seleccionado.
func (t *TabPagosImpuesto) ProcesarEnvioPago() {
	idx := int(t.ComboImp.Selected())
	if idx < 0 || idx >= len(t.impuestosCombo) {
		mostrarErrorCooperativa(t.win, "Faltan datos",
			"Seleccione el impuesto al que corresponde el pago.")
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

	impuesto := t.impuestosCombo[idx]
	if monto > impuesto.Saldo()+0.005 {
		mostrarErrorCooperativa(t.win, "Importe inválido",
			fmt.Sprintf("El monto supera el saldo pendiente del impuesto: $ %s.",
				formatearMoneda(impuesto.Saldo())))
		return
	}

	// Insertar el pago en la base: la tabla toma la constante 3 y el
	// idRegistro el id del impuesto (ver db/impuestos.go).
	if dbImpuestos == nil {
		mostrarErrorCooperativa(t.win, "Error de conexión",
			"No se pudo conectar con la base de datos.")
		return
	}
	if err := dbImpuestos.AgregarPagoImpuesto(modelos.PagoImpuesto{
		IdRegistro: impuesto.Id,
		Fecha:      fecha.Format("02/01/2006"),
		Importe:    monto,
		UsuarioUM:  t.usuarioUM,
	}); err != nil {
		mostrarErrorCooperativa(t.win, "Error al guardar",
			fmt.Sprintf("No se pudo registrar el pago: %v", err))
		return
	}

	// Refrescar primero la tabla principal, que vuelve a leer impuestos y
	// pagos desde la base, y después el combo, que se arma sobre
	// globalImpuestos ya actualizado (así el saldo recién pagado queda bien).
	if t.AlRegistrarPago != nil {
		t.AlRegistrarPago()
	}
	t.actualizarComboImpuestos()
}

// NewImpuestos muestra la pantalla de Impuestos.
func NewImpuestos(contenedor *gtk.Box, win *gtk.Window, usuarioUM int) {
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
		{"Periodo", "Periodo", false},
		{"Importe", "Importe", false},
		{"Importe Pago", "ImportePago", false},
		{"Saldo", "Saldo", false},
		{"Pagos", "AccionPagos", false},
		{"Observación", "Observacion", true},
	}

	for _, c := range columnas {
		col := gtk.NewColumnViewColumn(c.Titulo, crearFabricaImpuesto(win, c.Campo))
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

	llenarTablaImpuestos(win, store)

	scroll := gtk.NewScrolledWindow()
	scroll.SetChild(tabla)
	scroll.SetVExpand(true)

	// 2. Título de la pantalla.
	lblTitulo := gtk.NewLabel("")
	lblTitulo.SetMarkup("<b>Impuestos</b>")
	lblTitulo.SetXAlign(0)
	lblTitulo.SetMarginStart(5)

	// 3. Resumen de la tabla.
	lblResumen := gtk.NewLabel("")
	lblResumen.SetXAlign(0)
	lblResumen.SetMarginStart(5)
	lblResumen.AddCSSClass("text-primary")

	actualizarResumen := func() {
		var total, pagado float64
		for _, i := range globalImpuestos {
			total += i.Importe
			pagado += i.ImportePago()
		}
		lblResumen.SetText(fmt.Sprintf(
			"Impuestos cargados: %d    Total: $ %s    Pagado: $ %s    Saldo: $ %s",
			len(globalImpuestos), formatearMoneda(total),
			formatearMoneda(pagado), formatearMoneda(total-pagado)))
	}
	actualizarResumen()

	// 4. Pestaña de Pagos.
	tabPagos := NuevoTabPagosImpuesto(win, usuarioUM)
	tabPagos.AlRegistrarPago = func() {
		// Volver a leer los pagos para reflejar el importe acumulado y la
		// cantidad de pagos en la tabla principal.
		llenarTablaImpuestos(win, store)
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

	// Combo de cuentas contables imputables (rango 1-50-% de Impuestos).
	var opciones []string
	cuentas, err := dbCuentas.ListaCuentas()
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudieron obtener las cuentas: %v", err))
	} else {
		for _, c := range cuentas {
			// Solo las cuentas de Impuestos (1-50-...). Se omite la cuenta
			// de rubro (imputable = 0), que es solo un encabezado.
			if !strings.HasPrefix(c.Numero, "1-50-") || !c.Imputable {
				continue
			}
			opciones = append(opciones, fmt.Sprintf("%s - %s", c.Numero, c.Nombre))
		}
	}
	dropdown := gtk.NewDropDownFromStrings(opciones)
	dropdown.SetHExpand(true)

	txtFecha := entradas.NewFecha()
	_ = txtFecha.SetFecha(time.Now().Format("02/01/2006"))

	txtPeriodo := gtk.NewEntry()
	txtPeriodo.SetPlaceholderText("2026 / 2017-2024")
	txtPeriodo.SetHExpand(true)

	txtImporte := entradas.NewNumerico("#.###,00")

	txtObservacion := gtk.NewEntry()
	txtObservacion.SetPlaceholderText("Observaciones")
	txtObservacion.SetHExpand(true)

	grid.Attach(etiqueta("Cuenta:"), 0, 0, 1, 1)
	grid.Attach(dropdown, 1, 0, 1, 1)
	grid.Attach(etiqueta("Fecha:"), 2, 0, 1, 1)
	grid.Attach(txtFecha, 3, 0, 1, 1)

	grid.Attach(etiqueta("Período:"), 0, 1, 1, 1)
	grid.Attach(txtPeriodo, 1, 1, 1, 1)
	grid.Attach(etiqueta("Importe:"), 2, 1, 1, 1)
	grid.Attach(txtImporte.Object(), 3, 1, 1, 1)

	grid.Attach(etiqueta("Observación:"), 0, 2, 1, 1)
	grid.Attach(txtObservacion, 1, 2, 3, 1)

	cmdAgregar := gtk.NewButtonWithLabel("Agregar Impuesto")
	cmdAgregar.SetHAlign(gtk.AlignCenter)
	cmdAgregar.AddCSSClass("suggested-action")

	formBox := gtk.NewBox(gtk.OrientationVertical, 10)
	formBox.SetMarginTop(10)
	formBox.SetMarginBottom(10)
	formBox.SetMarginStart(10)
	formBox.SetMarginEnd(10)
	formBox.Append(grid)
	formBox.Append(cmdAgregar)

	// 6. Notebook con las dos pestañas, igual que Gastos Varios.
	notebook := gtk.NewNotebook()
	notebook.AppendPage(formBox, gtk.NewLabel("Nuevo Impuesto"))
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

	// 8. Evento del botón Agregar: inserta el impuesto en la tabla impuestos.
	cmdAgregar.ConnectClicked(func() {
		fecha, err := txtFecha.GetFecha()
		if err != nil {
			mostrarErrorCooperativa(win, "Fecha inválida",
				"Ingrese una fecha válida en formato DD/MM/AAAA.")
			return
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
				"Seleccione la cuenta del impuesto.")
			return
		}

		if dbImpuestos == nil {
			mostrarErrorCooperativa(win, "Error de conexión",
				"No se pudo conectar con la base de datos.")
			return
		}

		if _, errInsert := dbImpuestos.AgregarImpuesto(modelos.Impuesto{
			Cuenta:      cuenta,
			Periodo:     strings.TrimSpace(txtPeriodo.Text()),
			Fecha:       fecha.Format("02/01/2006"),
			Importe:     importe,
			Observacion: strings.TrimSpace(txtObservacion.Text()),
			UsuarioUM:   usuarioUM,
		}); errInsert != nil {
			mostrarErrorCooperativa(win, "Error al guardar",
				fmt.Sprintf("No se pudo registrar el impuesto: %v", errInsert))
			return
		}

		// Volver a leer la tabla desde la base y refrescar el resumen.
		llenarTablaImpuestos(win, store)
		actualizarResumen()
		// El nuevo impuesto pasa a estar disponible en la pestaña Pagos.
		tabPagos.actualizarComboImpuestos()

		// Limpiar el formulario para el próximo impuesto.
		txtImporte.SetText("")
		txtPeriodo.SetText("")
		txtObservacion.SetText("")
		_ = txtFecha.SetFecha(time.Now().Format("02/01/2006"))
	})
}
