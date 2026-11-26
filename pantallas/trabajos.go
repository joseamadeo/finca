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

var dbTrabajos, _ = db.NewDBTrabajos()

// globalTrabajos mantiene las filas que muestra la grilla, leídas desde la
// base y ya filtradas por el combo Obrero (ver llenarTablaTrabajos). Los
// pagos vienen anidados en cada trabajo.
var globalTrabajos []*modelos.Trabajo

// filtroObreroTrabajos es el id del obrero activo seleccionado en la barra.
// El combo solo ofrece obreros activos (sin ítem "(Todos)"), así que el valor
// es 0 únicamente cuando no hay obreros activos en el padrón. Se usa tanto
// para filtrar la grilla como para asignar el obrero al trabajo nuevo.
var filtroObreroTrabajos int

// indiceCeldaTrabajo obtiene el índice del registro que muestra una celda del
// ColumnView. El modelo es un ListStore de StringObject con el índice.
func indiceCeldaTrabajo(cell *gtk.ColumnViewCell) (int, bool) {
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
	if idx < 0 || idx >= len(globalTrabajos) {
		return 0, false
	}
	return idx, true
}

// crearFabricaTrabajo arma la fábrica de celdas para cada columna de la tabla.
func crearFabricaTrabajo(win *gtk.Window, campo string) *gtk.ListItemFactory {
	factory := gtk.NewSignalListItemFactory()

	// La columna "Pagos" no muestra texto: pone un botón por fila que abre
	// el detalle de todos los pagos del trabajo (puede haber varios).
	if campo == "AccionPagos" {
		factory.ConnectSetup(func(obj *glib.Object) {
			cell := obj.Cast().(*gtk.ColumnViewCell)
			btn := gtk.NewButtonWithLabel("Ver")
			btn.SetHAlign(gtk.AlignCenter)
			btn.ConnectClicked(func() {
				if idx, ok := indiceCeldaTrabajo(cell); ok {
					mostrarPagosTrabajo(win, globalTrabajos[idx])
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
			idx, ok := indiceCeldaTrabajo(cell)
			if !ok {
				return
			}
			cantidad := globalTrabajos[idx].CantidadPagos()
			if cantidad > 0 {
				btn.SetLabel(fmt.Sprintf("Ver (%d)", cantidad))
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
		case "Cantidad", "Importe", "ImportePago", "PrecioUnitario", "Saldo":
			// Las columnas numéricas se alinean a la derecha.
			label.SetXAlign(1)
			label.SetHExpand(true)
		case "Fecha", "Cuenta":
			// Fechas y códigos se muestran centrados.
			label.SetXAlign(0.5)
			label.SetHExpand(true)
		case "NombreCuenta", "Detalle", "Observacion":
			// El texto se lee de izquierda a derecha y ocupa el ancho que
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
		idx, ok := indiceCeldaTrabajo(cell)
		if !ok {
			return
		}

		t := globalTrabajos[idx]
		child := cell.Child()
		label, ok := child.(*gtk.Label)
		if !ok {
			return
		}

		switch campo {
		case "Fecha":
			label.SetText(t.Fecha)
		case "Cuenta":
			label.SetText(t.Cuenta)
		case "NombreCuenta":
			// El nombre viene de la tabla cuentas (JOIN en ListarTrabajos).
			// Si la cuenta no está en el plan, se muestra el número.
			nombre := t.NombreCuenta
			if nombre == "" {
				nombre = t.Cuenta
			}
			label.SetText(nombre)
		case "Cantidad":
			label.SetText(formatearMoneda(t.Cantidad))
		case "Importe":
			label.SetText(formatearMoneda(t.Importe))
		case "ImportePago":
			label.SetText(formatearMoneda(t.ImportePago()))
		case "PrecioUnitario":
			// Precio vigente en tarifas para la unidad de la cuenta y la
			// fecha del trabajo. Sin tarifa aplicable se muestra un guión.
			if t.PrecioUnitario > 0 {
				label.SetText(formatearMoneda(t.PrecioUnitario))
			} else {
				label.SetText("—")
			}
		case "Saldo":
			label.SetText(formatearMoneda(t.Saldo()))
		case "Detalle":
			label.SetText(t.Detalle)
		case "Observacion":
			label.SetText(t.Observacion)
		}
	})

	return &factory.ListItemFactory
}

// llenarTablaTrabajos vuelve a leer los trabajos (y sus pagos) desde la base
// y carga las filas en el ColumnView.
func llenarTablaTrabajos(win *gtk.Window, store *gio.ListStore) {
	if dbTrabajos == nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			"No se pudo conectar con la base de datos.")
		return
	}

	trabajos, err := dbTrabajos.ListarTrabajos()
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudieron obtener los trabajos: %v", err))
		return
	}

	// Se queda solo con los trabajos del obrero seleccionado en la barra.
	// El filtro en 0 solo ocurre si no hay obreros activos: en ese caso se
	// muestran todos para no dejar la grilla vacía.
	visibles := make([]*modelos.Trabajo, 0, len(trabajos))
	for i := range trabajos {
		t := &trabajos[i]
		if filtroObreroTrabajos == 0 || t.IdObrero == filtroObreroTrabajos {
			visibles = append(visibles, t)
		}
	}
	globalTrabajos = visibles

	store.RemoveAll()
	for i := range globalTrabajos {
		strObj := gtk.NewStringObject(strconv.Itoa(i))
		store.Append(glib.BaseObject(strObj))
	}
}

// mostrarPagosTrabajo abre un diálogo con el detalle de los pagos
// individuales de un trabajo y su saldo.
func mostrarPagosTrabajo(win *gtk.Window, t *modelos.Trabajo) {
	dialog := gtk.NewWindow()
	dialog.SetApplication(win.Application())
	dialog.SetTitle("Pagos del trabajo")
	dialog.SetModal(true)
	dialog.SetTransientFor(win)
	dialog.SetDefaultSize(460, 320)

	box := gtk.NewBox(gtk.OrientationVertical, 8)
	box.SetMarginTop(15)
	box.SetMarginBottom(15)
	box.SetMarginStart(15)
	box.SetMarginEnd(15)
	dialog.SetChild(box)

	textoEnc := fmt.Sprintf("%d - Cuenta: %s | Fecha: %s",
		t.Anio, t.Cuenta, t.Fecha)
	if t.NombreObrero != "" {
		textoEnc += " | Obrero: " + t.NombreObrero
	}
	encabezado := gtk.NewLabel(textoEnc)
	encabezado.SetXAlign(0)
	box.Append(encabezado)

	if len(t.Detalle) > 0 {
		lblDetalle := gtk.NewLabel(t.Detalle)
		lblDetalle.SetXAlign(0)
		lblDetalle.SetWrap(true)
		box.Append(lblDetalle)
	}

	if len(t.Pagos) == 0 {
		box.Append(gtk.NewLabel("Este trabajo no tiene pagos registrados."))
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

		for i, p := range t.Pagos {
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
		"Importe trabajo: $ %s    Total pagado: $ %s    Saldo: $ %s",
		formatearMoneda(t.Importe), formatearMoneda(t.ImportePago()),
		formatearMoneda(t.Saldo())))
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

// TabPagosTrabajo representa la pestaña de Pagos de la pantalla Trabajos.
// Permite registrar uno o varios pagos sobre el trabajo seleccionado.
type TabPagosTrabajo struct {
	Contenedor    *gtk.Box
	ComboTrabajos *gtk.DropDown
	EntryFecha    *entradas.Fecha
	EntryMonto    *entradas.Numerico
	BtnGuardar    *gtk.Button

	// trabajosCombo mantiene, en el mismo orden que el DropDown, los
	// trabajos con saldo pendiente. El índice seleccionado permite
	// recuperar el trabajo que recibe el pago.
	trabajosCombo []*modelos.Trabajo
	win           *gtk.Window
	usuarioUM     int

	// AlRegistrarPago se invoca después de agregar un pago para que la
	// tabla principal vuelva a dibujarse.
	AlRegistrarPago func()
}

// NuevoTabPagosTrabajo construye la capa de presentación de la pestaña Pagos.
func NuevoTabPagosTrabajo(win *gtk.Window, usuarioUM int) *TabPagosTrabajo {
	t := &TabPagosTrabajo{win: win, usuarioUM: usuarioUM}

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

	// Fila 0: Selección del trabajo.
	lblTrabajo := gtk.NewLabel("Seleccionar Trabajo:")
	lblTrabajo.SetHAlign(gtk.AlignEnd)
	t.ComboTrabajos = gtk.NewDropDownFromStrings(nil)
	grid.Attach(lblTrabajo, 0, 0, 1, 1)
	grid.Attach(t.ComboTrabajos, 1, 0, 1, 1)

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
	t.BtnGuardar = gtk.NewButtonWithLabel("Registrar Pago en Trabajo")
	t.BtnGuardar.SetHAlign(gtk.AlignCenter)
	t.BtnGuardar.AddCSSClass("suggested-action")
	t.Contenedor.Append(t.BtnGuardar)

	t.BtnGuardar.ConnectClicked(func() { t.ProcesarEnvioPago() })

	// Al cambiar el trabajo seleccionado se cargan su fecha y el saldo.
	glib.BaseObject(t.ComboTrabajos).NotifyProperty("selected-item", func() {
		t.cargarDatosTrabajoSeleccionado()
	})

	// Cargar los trabajos con saldo pendiente.
	t.actualizarComboTrabajos()

	return t
}

// actualizarComboTrabajos llena el combo con los trabajos que todavía tengan
// saldo pendiente.
func (t *TabPagosTrabajo) actualizarComboTrabajos() {
	t.trabajosCombo = t.trabajosCombo[:0]
	var opciones []string

	for i := range globalTrabajos {
		tr := globalTrabajos[i]
		// Solo se ofrecen trabajos con saldo pendiente. Se usa una
		// tolerancia de medio centavo para evitar diferencias de redondeo.
		if tr.Saldo() <= 0.005 {
			continue
		}
		t.trabajosCombo = append(t.trabajosCombo, tr)
		texto := fmt.Sprintf("%s - %s", tr.Fecha, tr.Cuenta)
		if tr.NombreObrero != "" {
			texto += " - " + tr.NombreObrero
		}
		opciones = append(opciones, texto+" - $ "+formatearMoneda(tr.Saldo()))
	}

	t.ComboTrabajos.SetModel(gtk.NewStringList(opciones))
	if len(opciones) > 0 {
		t.ComboTrabajos.SetSelected(0)
		t.cargarDatosTrabajoSeleccionado()
	} else {
		t.ComboTrabajos.SetSelected(gtk.InvalidListPosition)
		// Sin trabajos pendientes se limpia el monto para no dejar un
		// valor viejo en el formulario.
		t.EntryMonto.SetText("")
	}
}

// cargarDatosTrabajoSeleccionado completa la fecha de pago con la fecha del
// trabajo y el monto con su saldo pendiente.
func (t *TabPagosTrabajo) cargarDatosTrabajoSeleccionado() {
	idx := int(t.ComboTrabajos.Selected())
	if idx < 0 || idx >= len(t.trabajosCombo) {
		return
	}

	tr := t.trabajosCombo[idx]

	// Fecha de pago: la fecha del trabajo seleccionado, igual que el monto
	// se pre-carga con el saldo pendiente.
	_ = t.EntryFecha.SetFecha(tr.Fecha)

	// Monto: saldo del trabajo (importe menos pagos realizados).
	// SetText espera el decimal con coma, porque interpreta el punto como
	// separador de miles.
	saldo := strings.ReplaceAll(fmt.Sprintf("%.2f", tr.Saldo()), ".", ",")
	t.EntryMonto.SetText(saldo)
}

// ProcesarEnvioPago valida los datos y agrega el pago al trabajo seleccionado.
func (t *TabPagosTrabajo) ProcesarEnvioPago() {
	idx := int(t.ComboTrabajos.Selected())
	if idx < 0 || idx >= len(t.trabajosCombo) {
		mostrarErrorCooperativa(t.win, "Faltan datos",
			"Seleccione el trabajo al que corresponde el pago.")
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

	trabajo := t.trabajosCombo[idx]
	if monto > trabajo.Saldo()+0.005 {
		mostrarErrorCooperativa(t.win, "Importe inválido",
			fmt.Sprintf("El monto supera el saldo pendiente del trabajo: $ %s.",
				formatearMoneda(trabajo.Saldo())))
		return
	}

	// Insertar el pago en la base: la tabla toma la constante 5 y el
	// idRegistro el id del trabajo (ver db/trabajos.go).
	if dbTrabajos == nil {
		mostrarErrorCooperativa(t.win, "Error de conexión",
			"No se pudo conectar con la base de datos.")
		return
	}
	if err := dbTrabajos.AgregarPagoTrabajo(modelos.PagoTrabajo{
		IdRegistro: trabajo.Id,
		Fecha:      fecha.Format("02/01/2006"),
		Importe:    monto,
		UsuarioUM:  t.usuarioUM,
	}); err != nil {
		mostrarErrorCooperativa(t.win, "Error al guardar",
			fmt.Sprintf("No se pudo registrar el pago: %v", err))
		return
	}

	// Refrescar primero la tabla principal, que vuelve a leer trabajos y
	// pagos desde la base, y después el combo, que se arma sobre
	// globalTrabajos ya actualizado (así el saldo del trabajo recién
	// pagado queda bien).
	if t.AlRegistrarPago != nil {
		t.AlRegistrarPago()
	}
	t.actualizarComboTrabajos()
}

// NewTrabajos muestra la pantalla de Trabajos.
func NewTrabajos(contenedor *gtk.Box, win *gtk.Window, usuarioUM int) {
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
		{"Nombre Cuenta", "NombreCuenta", false},
		{"Cantidad", "Cantidad", false},
		{"Precio unitario", "PrecioUnitario", false},
		{"Imp.Unitario", "Importe", false},
		{"Importe Pagado", "ImportePago", false},
		{"Saldo", "Saldo", false},
		{"Pagos", "AccionPagos", false},
		{"Detalle", "Detalle", true},
		{"Observación", "Observacion", true},
	}

	for _, c := range columnas {
		col := gtk.NewColumnViewColumn(c.Titulo, crearFabricaTrabajo(win, c.Campo))
		col.SetExpand(c.Expand)
		col.SetResizable(true)
		tabla.AppendColumn(col)
	}

	// GTK no expone una API pública para alinear el título de una columna,
	// por eso se recorre el widget interno de la cabecera y se centran los
	// títulos.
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

	// Se declaran acá porque el evento de la combo de la barra de obreros
	// los usa y todavía no están construidos en este punto.
	var actualizarResumen func()
	var tabPagos *TabPagosTrabajo

	// 2. Barra de obrero: va entre el título y la grilla. Filtra lo que se
	// muestra (grilla, resumen y combo de la pestaña Pagos) y define el
	// obrero al que se le asigna el trabajo nuevo.
	lblObreroBarra := gtk.NewLabel("Obrero:")
	lblObreroBarra.SetHAlign(gtk.AlignEnd)

	// Solo se listan los obreros activos: se sacó el ítem "(Todos)".
	var obrerosCombo []modelos.Obrero
	if listaObreros, errObreros := dbObreros.ListarObreros(); errObreros != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudo obtener el padrón de obreros: %v", errObreros))
	} else {
		for _, o := range listaObreros {
			if !o.Activo {
				continue
			}
			obrerosCombo = append(obrerosCombo, o)
		}
	}
	var opcionesObrero []string
	for _, o := range obrerosCombo {
		opcionesObrero = append(opcionesObrero, o.Nombre)
	}
	dropdownObrero := gtk.NewDropDownFromStrings(opcionesObrero)
	dropdownObrero.SetHExpand(true)
	if len(opcionesObrero) > 0 {
		dropdownObrero.SetSelected(0)
	}

	// campoDato arma un par "título en negrita + valor" para la información
	// del obrero seleccionado.
	campoDato := func(titulo string) (*gtk.Box, *gtk.Label) {
		box := gtk.NewBox(gtk.OrientationHorizontal, 5)
		lblCampo := gtk.NewLabel("")
		lblCampo.SetMarkup("<b>" + titulo + "</b>")
		lblValor := gtk.NewLabel("—")
		box.Append(lblCampo)
		box.Append(lblValor)
		return box, lblValor
	}
	boxCUIT, lblValorCUIT := campoDato("CUIT:")
	boxMercadoPago, lblValorMercadoPago := campoDato("MercadoPago:")

	barraObrero := gtk.NewBox(gtk.OrientationHorizontal, 15)
	barraObrero.SetMarginStart(5)
	barraObrero.SetMarginEnd(5)
	barraObrero.Append(lblObreroBarra)
	barraObrero.Append(dropdownObrero)
	barraObrero.Append(boxCUIT)
	barraObrero.Append(boxMercadoPago)

	// datoObtenido evita dejar el campo vacío: muestra un guión largo.
	datoObtenido := func(texto string) string {
		if strings.TrimSpace(texto) == "" {
			return "—"
		}
		return texto
	}

	// aplicarObreroSeleccionado filtra los datos, refresca la grilla, el
	// resumen y el combo de trabajos de la pestaña Pagos.
	aplicarObreroSeleccionado := func() {
		idx := int(dropdownObrero.Selected())
		obrero := modelos.Obrero{}
		if idx >= 0 && idx < len(obrerosCombo) {
			obrero = obrerosCombo[idx]
		}
		filtroObreroTrabajos = obrero.Id

		if obrero.Id == 0 {
			lblValorCUIT.SetText("—")
			lblValorMercadoPago.SetText("—")
		} else {
			lblValorCUIT.SetText(datoObtenido(obrero.Cuit))
			lblValorMercadoPago.SetText(datoObtenido(obrero.MercadoPago))
		}

		llenarTablaTrabajos(win, store)
		if actualizarResumen != nil {
			actualizarResumen()
		}
		if tabPagos != nil {
			tabPagos.actualizarComboTrabajos()
		}
	}

	glib.BaseObject(dropdownObrero).NotifyProperty("selected-item", aplicarObreroSeleccionado)
	aplicarObreroSeleccionado()

	scroll := gtk.NewScrolledWindow()
	scroll.SetChild(tabla)
	scroll.SetVExpand(true)

	// 3. Título de la pantalla.
	lblTitulo := gtk.NewLabel("")
	lblTitulo.SetMarkup("<b>Trabajos Semanal</b>")
	lblTitulo.SetXAlign(0)
	lblTitulo.SetMarginStart(5)

	// 4. Resumen de la tabla.
	lblResumen := gtk.NewLabel("")
	lblResumen.SetXAlign(0)
	lblResumen.SetMarginStart(5)
	lblResumen.AddCSSClass("text-primary")

	actualizarResumen = func() {
		var total, pagado float64
		for _, t := range globalTrabajos {
			total += t.Importe
			pagado += t.ImportePago()
		}
		lblResumen.SetText(fmt.Sprintf(
			"Trabajos cargados: %d    Total: $ %s    Pagado: $ %s    Saldo: $ %s",
			len(globalTrabajos), formatearMoneda(total),
			formatearMoneda(pagado), formatearMoneda(total-pagado)))
	}
	actualizarResumen()

	// 5. Pestaña de Pagos.
	tabPagos = NuevoTabPagosTrabajo(win, usuarioUM)
	tabPagos.AlRegistrarPago = func() {
		// Volver a leer los pagos para reflejar el importe acumulado y la
		// cantidad de pagos en la tabla principal.
		llenarTablaTrabajos(win, store)
		actualizarResumen()
	}

	// 6. Formulario de alta.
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

	// Los tres rubros de trabajo. El combo de tipo filtra después el combo
	// de cuentas, para que "Atada" de al tanto y "Atada" de obreros no se
	// confundan (tienen unidades y precios distintos).
	gruposCuenta := []struct {
		Titulo  string
		Prefijo string
	}{
		{"Trabajos al tanto", "1-01-"},
		{"Trabajos Tractos", "1-02-"},
		{"Obreros", "1-03-"},
	}
	opcionesGrupo := make([]string, 0, len(gruposCuenta))
	for _, g := range gruposCuenta {
		opcionesGrupo = append(opcionesGrupo, g.Titulo)
	}
	cmbGrupo := gtk.NewDropDownFromStrings(opcionesGrupo)
	cmbGrupo.SetHExpand(true)
	cmbGrupo.SetSelected(0)

	// Se cargan una sola vez todas las cuentas imputables de los tres rubros.
	var cuentasTrabajo []*db.DBCuentas
	cuentas, err := dbCuentas.ListaCuentas()
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudieron obtener las cuentas: %v", err))
	} else {
		for _, c := range cuentas {
			if !c.Imputable {
				continue
			}
			for _, g := range gruposCuenta {
				if strings.HasPrefix(c.Numero, g.Prefijo) {
					cuentasTrabajo = append(cuentasTrabajo, c)
					break
				}
			}
		}
	}
	dropdown := gtk.NewDropDownFromStrings(nil)
	dropdown.SetHExpand(true)

	txtFecha := entradas.NewFecha()
	_ = txtFecha.SetFecha(time.Now().Format("02/01/2006"))

	txtCantidad := entradas.NewNumerico("#.###,00")
	txtImporte := entradas.NewNumerico("#.###,00")

	txtDetalle := gtk.NewEntry()
	txtDetalle.SetPlaceholderText("Cuartel 1: 78 hileras x 4.000 = 312.000; ...")
	txtDetalle.SetHExpand(true)

	txtObservacion := gtk.NewEntry()
	txtObservacion.SetPlaceholderText("Observaciones")
	txtObservacion.SetHExpand(true)

	lblPrecioUnitario := gtk.NewLabel("—")
	lblPrecioUnitario.SetXAlign(0)
	lblPrecioUnitario.AddCSSClass("text-primary")

	// cuentaDelDropdown devuelve solo el número de cuenta del texto
	// "1-01-00-01 - Poda Viña" que muestra el combo.
	cuentaDelDropdown := func() string {
		selected := dropdown.SelectedItem()
		if selected == nil {
			return ""
		}
		strObj, ok := selected.Cast().(*gtk.StringObject)
		if !ok {
			return ""
		}
		texto := strObj.String()
		if idx := strings.Index(texto, " - "); idx != -1 {
			return texto[:idx]
		}
		return texto
	}

	precioUnitarioActual := 0.0

	// actualizarImporte calcula el importe como precio unitario por cantidad.
	// Si no hay tarifa aplicable, deja el campo libre para carga manual.
	actualizarImporte := func() {
		if precioUnitarioActual <= 0 {
			return
		}
		cantidad := 0.0
		if texto := strings.TrimSpace(txtCantidad.FormatoDB()); texto != "" {
			cantidad, _ = strconv.ParseFloat(texto, 64)
		}
		importe := strings.ReplaceAll(
			fmt.Sprintf("%.2f", precioUnitarioActual*cantidad), ".", ",")
		txtImporte.SetText(importe)
	}

	// actualizarPrecioUnitario busca la tarifa vigente para la cuenta y la
	// fecha elegidas (entre las unidades de pago de la cuenta), actualiza la
	// etiqueta y recalcula el importe.
	actualizarPrecioUnitario := func() {
		precioUnitarioActual = 0
		lblPrecioUnitario.SetText("—")

		cuenta := cuentaDelDropdown()
		fecha, errFecha := txtFecha.GetFecha()
		if cuenta == "" || errFecha != nil || dbTrabajos == nil {
			return
		}
		precio, err := dbTrabajos.PrecioUnitario(cuenta, fecha.Format("02/01/2006"))
		if err != nil || precio <= 0 {
			return
		}
		precioUnitarioActual = precio
		lblPrecioUnitario.SetText("$ " + formatearMoneda(precio))
		actualizarImporte()
	}

	// actualizarComboCuentas recarga el combo con las cuentas del rubro
	// elegido y fuerza el recálculo del precio para la primera.
	actualizarComboCuentas := func() {
		indiceGrupo := int(cmbGrupo.Selected())
		if indiceGrupo < 0 || indiceGrupo >= len(gruposCuenta) {
			return
		}
		prefijo := gruposCuenta[indiceGrupo].Prefijo
		var opciones []string
		for _, c := range cuentasTrabajo {
			if !strings.HasPrefix(c.Numero, prefijo) {
				continue
			}
			opciones = append(opciones, fmt.Sprintf("%s - %s", c.Numero, c.Nombre))
		}
		dropdown.SetModel(gtk.NewStringList(opciones))
		if len(opciones) > 0 {
			dropdown.SetSelected(0)
		} else {
			dropdown.SetSelected(gtk.InvalidListPosition)
		}
		actualizarPrecioUnitario()
	}

	// Cambiar el rubro, la cuenta, la fecha o la cantidad refresca el precio
	// y el importe derivado.
	glib.BaseObject(cmbGrupo).NotifyProperty("selected-item", actualizarComboCuentas)
	glib.BaseObject(dropdown).NotifyProperty("selected-item", actualizarPrecioUnitario)
	if entryFecha := entryDeFecha(txtFecha); entryFecha != nil {
		glib.BaseObject(entryFecha).NotifyProperty("text", actualizarPrecioUnitario)
	}
	glib.BaseObject(txtCantidad.Object()).NotifyProperty("text", actualizarImporte)
	actualizarComboCuentas()

	grid.Attach(etiqueta("Tipo:"), 0, 0, 1, 1)
	grid.Attach(cmbGrupo, 1, 0, 1, 1)
	grid.Attach(etiqueta("Cuenta:"), 2, 0, 1, 1)
	grid.Attach(dropdown, 3, 0, 1, 1)

	grid.Attach(etiqueta("Fecha:"), 0, 1, 1, 1)
	grid.Attach(txtFecha, 1, 1, 1, 1)
	grid.Attach(etiqueta("Cantidad:"), 2, 1, 1, 1)
	grid.Attach(txtCantidad.Object(), 3, 1, 1, 1)

	grid.Attach(etiqueta("Precio unitario:"), 0, 2, 1, 1)
	grid.Attach(lblPrecioUnitario, 1, 2, 1, 1)
	grid.Attach(etiqueta("Importe ($):"), 2, 2, 1, 1)
	grid.Attach(txtImporte.Object(), 3, 2, 1, 1)

	grid.Attach(etiqueta("Detalle:"), 0, 3, 1, 1)
	grid.Attach(txtDetalle, 1, 3, 3, 1)

	grid.Attach(etiqueta("Observación:"), 0, 4, 1, 1)
	grid.Attach(txtObservacion, 1, 4, 3, 1)

	cmdAgregar := gtk.NewButtonWithLabel("Agregar Trabajo")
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
	notebook.AppendPage(formBox, gtk.NewLabel("Nuevo Trabajo"))
	notebook.AppendPage(tabPagos.Contenedor, gtk.NewLabel("Pagos"))

	// 7. Contenedor principal de la pantalla.
	vbox := gtk.NewBox(gtk.OrientationVertical, 10)
	vbox.SetMarginTop(10)
	vbox.SetMarginBottom(10)
	vbox.SetMarginStart(10)
	vbox.SetMarginEnd(10)
	vbox.Append(lblTitulo)
	vbox.Append(barraObrero)
	vbox.Append(scroll)
	vbox.Append(lblResumen)
	vbox.Append(notebook)
	contenedor.Append(vbox)

	// 8. Evento del botón Agregar: inserta el trabajo en la tabla trabajos.
	cmdAgregar.ConnectClicked(func() {
		fecha, err := txtFecha.GetFecha()
		if err != nil {
			mostrarErrorCooperativa(win, "Fecha inválida",
				"Ingrese una fecha válida en formato DD/MM/AAAA.")
			return
		}

		// La cantidad es opcional: hay trabajos sin unidades (ej. cortar
		// cañota). En blanco se guarda 0.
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

		cuenta := cuentaDelDropdown()
		if cuenta == "" {
			mostrarErrorCooperativa(win, "Faltan datos",
				"Seleccione la cuenta del trabajo.")
			return
		}

		// Obrero del trabajo nuevo: el activo seleccionado en la barra.
		// Con 0 (no hay obreros activos) se guarda NULL en la base.
		idObrero := filtroObreroTrabajos

		if dbTrabajos == nil {
			mostrarErrorCooperativa(win, "Error de conexión",
				"No se pudo conectar con la base de datos.")
			return
		}

		if _, errInsert := dbTrabajos.AgregarTrabajo(modelos.Trabajo{
			Cuenta:      cuenta,
			Fecha:       fecha.Format("02/01/2006"),
			IdObrero:    idObrero,
			Cantidad:    cantidad,
			Importe:     importe,
			Detalle:     strings.TrimSpace(txtDetalle.Text()),
			Observacion: strings.TrimSpace(txtObservacion.Text()),
			UsuarioUM:   usuarioUM,
		}); errInsert != nil {
			mostrarErrorCooperativa(win, "Error al guardar",
				fmt.Sprintf("No se pudo registrar el trabajo: %v", errInsert))
			return
		}

		// Volver a leer la tabla desde la base y refrescar el resumen.
		llenarTablaTrabajos(win, store)
		actualizarResumen()
		// El nuevo trabajo pasa a estar disponible en la pestaña Pagos.
		tabPagos.actualizarComboTrabajos()

		// Limpiar el formulario para el próximo trabajo. La barra de
		// obreros no se toca: se sigue viendo y filtrando el mismo.
		txtCantidad.SetText("")
		txtImporte.SetText("")
		txtDetalle.SetText("")
		txtObservacion.SetText("")
		_ = txtFecha.SetFecha(time.Now().Format("02/01/2006"))
	})
}

// entryDeFecha devuelve el GtkEntry interno del widget Fecha para poder
// suscribirse al cambio de texto y recalcular el precio unitario.
func entryDeFecha(f *entradas.Fecha) *gtk.Entry {
	base := gtk.BaseWidget(f.Box)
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
