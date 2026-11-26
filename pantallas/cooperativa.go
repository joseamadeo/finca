package pantallas

import (
	"finca/db"
	"finca/modelos"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/joseamadeo/appgtk/entradas"
)

var dbCooperativa, _ = db.NewDBCooperativo()

// globalFacturas y crearFabricaTextual alimentan la tabla de Cooperativa
// con los comprobantes de la tabla electrica (ver llenarTablaCooperativa).
var globalFacturas []*modelos.Factura

// TabPagosUnificado representa la pestaña 2 con un formulario único para las
// cuentas corrientes (las que empiezan con "1-04-" en la tabla cuentas).
type TabPagosUnificado struct {
	Contenedor      *gtk.Box
	BoxCuentas      *gtk.Box           // Contiene un botón de opción por cuenta
	radiosCuenta    []*gtk.CheckButton // Mismo orden que cuentasCombo
	cuentasCombo    []modelos.Cuenta   // Cuentas corrientes leídas de la base
	ComboFacturas   *gtk.DropDown
	EntryFechaPago  *entradas.Fecha    // Tu widget de entradas/fecha.go
	EntryMontoPago  *entradas.Numerico // Tu widget de entradas/numero.go
	BtnGuardar      *gtk.Button
	CuentaCorriente string // Número de la cuenta activa (ej.: 1-04-00-01)

	// facturasCombo mantiene, en el mismo orden que el DropDown, las facturas
	// de la cuenta activa. El índice seleccionado permite recuperar el id de
	// registro que se guarda en pagos.idRegistro.
	facturasCombo []*modelos.Factura
	win           *gtk.Window
	usuarioUM     int

	// AlRegistrarPago se invoca después de insertar un pago para que la tabla
	// principal vuelva a leer los datos desde la base.
	AlRegistrarPago func()
}

// NuevoTabPagosUnificado construye la capa de presentación de la Pestaña 2
func NuevoTabPagosUnificado(win *gtk.Window, usuarioUM int) *TabPagosUnificado {
	t := &TabPagosUnificado{win: win, usuarioUM: usuarioUM}

	// Contenedor vertical principal
	t.Contenedor = gtk.NewBox(gtk.OrientationVertical, 15)
	t.Contenedor.SetMarginTop(20)
	t.Contenedor.SetMarginBottom(20)
	t.Contenedor.SetMarginStart(20)
	t.Contenedor.SetMarginEnd(20)

	// --- 1. SECTOR DE SELECCIÓN DE CUENTA CORRIENTE ---
	// Los botones se arman dinámicamente desde la tabla cuentas.
	boxSeleccion := gtk.NewBox(gtk.OrientationHorizontal, 20)
	t.Contenedor.Append(boxSeleccion)
	t.BoxCuentas = boxSeleccion

	// --- 2. GRILLA DEL FORMULARIO ÚNICO ---
	grid := gtk.NewGrid()
	grid.SetRowSpacing(12)
	grid.SetColumnSpacing(15)
	t.Contenedor.Append(grid)

	// Fila 0: Selección de Comprobante/Factura
	lblFactura := gtk.NewLabel("Seleccionar Factura/Período:")
	lblFactura.SetHAlign(gtk.AlignStart)
	t.ComboFacturas = gtk.NewDropDownFromStrings(nil)
	grid.Attach(lblFactura, 0, 0, 1, 1)
	grid.Attach(t.ComboFacturas, 1, 0, 1, 1)

	// Fila 1: Fecha de Pago (Llama a tu componente de entradas/)
	lblFecha := gtk.NewLabel("Fecha de Pago:")
	lblFecha.SetHAlign(gtk.AlignStart)
	t.EntryFechaPago = entradas.NewFecha()
	grid.Attach(lblFecha, 0, 1, 1, 1)
	grid.Attach(t.EntryFechaPago, 1, 1, 1, 1)

	// Fila 2: Monto del Pago (Llama a tu componente de entradas/)
	lblMonto := gtk.NewLabel("Monto a Cargar ($):")
	lblMonto.SetHAlign(gtk.AlignStart)
	t.EntryMontoPago = entradas.NewNumerico("#.###,00")
	grid.Attach(lblMonto, 0, 2, 1, 1)
	grid.Attach(t.EntryMontoPago.Object(), 1, 2, 1, 1)

	// --- 3. BOTÓN DE ACCIÓN ---
	t.BtnGuardar = gtk.NewButtonWithLabel("Registrar Pago en Cuenta")
	t.BtnGuardar.SetHAlign(gtk.AlignCenter)
	t.BtnGuardar.AddCSSClass("suggested-action") // Botón azul destacado
	t.Contenedor.Append(t.BtnGuardar)

	// --- 4. CONEXIÓN DE EVENTOS ---
	// Evento al presionar Guardar
	t.BtnGuardar.ConnectClicked(func() { t.ProcesarEnvioPago() })

	// Al cambiar la factura seleccionada se cargan la fecha de hoy y el saldo.
	glib.BaseObject(t.ComboFacturas).NotifyProperty("selected-item", func() {
		t.cargarDatosFacturaSeleccionada()
	})

	// Cargar las cuentas corrientes desde la base y dejar la primera activa.
	t.cargarCuentasCorrientes()

	return t
}

// cargarCuentasCorrientes arma un botón de opción por cada cuenta contable de
// la base que empiece con "1-04-". La primera queda seleccionada por defecto.
func (t *TabPagosUnificado) cargarCuentasCorrientes() {
	cuentas, err := dbCooperativa.ObtenerCuentaContable()
	if err != nil {
		t.mostrarError("Error de conexión",
			fmt.Sprintf("No se pudieron obtener las cuentas corrientes: %v", err))
		return
	}

	t.cuentasCombo = append(t.cuentasCombo[:0], cuentas...)
	t.radiosCuenta = t.radiosCuenta[:0]

	var grupo *gtk.CheckButton
	for _, c := range cuentas {
		nombre := c.Nombre
		if nombre == "" {
			nombre = c.Numero
		}
		radio := gtk.NewCheckButtonWithLabel("Cuenta Corriente: " + nombre)
		if grupo != nil {
			radio.SetGroup(grupo) // Agrupa para que solo se pueda elegir uno
		} else {
			grupo = radio
		}
		radio.ConnectToggled(func() { t.AlternarCuentaCorriente() })
		t.BoxCuentas.Append(radio)
		t.radiosCuenta = append(t.radiosCuenta, radio)
	}

	if len(t.radiosCuenta) > 0 {
		t.radiosCuenta[0].SetActive(true)
	}
}

// AlternarCuentaCorriente cambia la cuenta activa según el botón seleccionado.
func (t *TabPagosUnificado) AlternarCuentaCorriente() {
	for i, radio := range t.radiosCuenta {
		if radio.Active() {
			t.CuentaCorriente = t.cuentasCombo[i].Numero
			t.actualizarComboFacturas(t.CuentaCorriente)
			return
		}
	}
}

// actualizarComboFacturas llena el combo con las facturas de la cuenta
// indicada que todavía tengan saldo pendiente.
func (t *TabPagosUnificado) actualizarComboFacturas(cuenta string) {
	facturas, err := dbCooperativa.ListarFacturas()
	if err != nil {
		t.mostrarError("Error de conexión",
			fmt.Sprintf("No se pudieron obtener las facturas: %v", err))
		return
	}

	t.facturasCombo = t.facturasCombo[:0]
	var opciones []string
	for i := range facturas {
		// Solo se ofrecen facturas de la cuenta activa que todavía tengan
		// saldo pendiente. Se usa una tolerancia de medio centavo para
		// evitar diferencias de redondeo al comparar importes.
		if facturas[i].Cuenta != cuenta || facturas[i].Saldo <= 0.005 {
			continue
		}
		t.facturasCombo = append(t.facturasCombo, &facturas[i])
		opciones = append(opciones, fmt.Sprintf("%d - %s", facturas[i].Numero, facturas[i].Periodo))
	}

	t.ComboFacturas.SetModel(gtk.NewStringList(opciones))
	if len(opciones) > 0 {
		t.ComboFacturas.SetSelected(0)
		t.cargarDatosFacturaSeleccionada()
	} else {
		t.ComboFacturas.SetSelected(gtk.InvalidListPosition)
		// Sin facturas pendientes se limpia el monto para no dejar un valor
		// viejo en el formulario.
		t.EntryMontoPago.SetText("")
	}
}

// cargarDatosFacturaSeleccionada completa la fecha de pago con la fecha actual
// y el monto con el saldo pendiente de la factura seleccionada.
func (t *TabPagosUnificado) cargarDatosFacturaSeleccionada() {
	idx := int(t.ComboFacturas.Selected())
	if idx < 0 || idx >= len(t.facturasCombo) {
		return
	}

	f := t.facturasCombo[idx]

	// Fecha de pago: hoy.
	_ = t.EntryFechaPago.SetFecha(time.Now().Format("02/01/2006"))

	// Monto: saldo de la factura (importe menos pagos realizados).
	// SetText espera el decimal con coma, porque interpreta el punto como
	// separador de miles.
	saldo := strings.ReplaceAll(fmt.Sprintf("%.2f", f.Saldo), ".", ",")
	t.EntryMontoPago.SetText(saldo)
}

// ProcesarEnvioPago valida los datos y registra el pago en la base de datos.
func (t *TabPagosUnificado) ProcesarEnvioPago() {
	idx := int(t.ComboFacturas.Selected())
	if idx < 0 || idx >= len(t.facturasCombo) {
		t.mostrarError("Faltan datos", "Seleccione la factura a la que corresponde el pago.")
		return
	}

	fecha, err := t.EntryFechaPago.GetFechaDB()
	if err != nil {
		t.mostrarError("Fecha inválida", "Ingrese una fecha de pago válida.")
		return
	}

	monto, err := strconv.ParseFloat(t.EntryMontoPago.FormatoDB(), 64)
	if err != nil || monto <= 0 {
		t.mostrarError("Importe inválido", "Ingrese un monto de pago mayor a cero.")
		return
	}

	factura := t.facturasCombo[idx]
	if err := dbCooperativa.AgregarPago(modelos.Pago{
		IdRegistro: factura.Id, // Número de registro de electrica
		Fecha:      fecha,
		Importe:    monto,
		UsuarioUM:  t.usuarioUM,
	}); err != nil {
		t.mostrarError("Error al guardar",
			fmt.Sprintf("No se pudo registrar el pago: %v", err))
		return
	}

	// Refrescar el combo de facturas (recarga los saldos y vuelve a cargar la
	// fecha de hoy y el monto de la factura seleccionada) y la tabla principal.
	t.actualizarComboFacturas(t.CuentaCorriente)
	if t.AlRegistrarPago != nil {
		t.AlRegistrarPago()
	}
}

// mostrarError presenta un diálogo modal de error sobre la ventana principal.
func (t *TabPagosUnificado) mostrarError(titulo, mensaje string) {
	mostrarErrorCooperativa(t.win, titulo, mensaje)
}

// formatearPeriodo deja solo los dígitos y arma el formato MM/AAAA.
// Por ejemplo: "012025" -> "01/2025", "1" -> "1", "012" -> "01/2".
func formatearPeriodo(texto string) string {
	var digitos strings.Builder
	for _, r := range texto {
		if r >= '0' && r <= '9' {
			digitos.WriteRune(r)
		}
	}
	d := digitos.String()
	if len(d) > 6 {
		d = d[:6]
	}
	if len(d) <= 2 {
		return d
	}
	return d[:2] + "/" + d[2:]
}

// crearEntradaPeriodo crea un Entry que solo acepta dígitos y los formatea
// automáticamente como MM/AAAA.
func crearEntradaPeriodo() *gtk.Entry {
	entry := gtk.NewEntry()
	entry.SetPlaceholderText("MM/AAAA")
	entry.SetMaxLength(7)
	entry.Connect("changed", func() {
		texto := entry.Text()
		if formateado := formatearPeriodo(texto); formateado != texto {
			entry.SetText(formateado)
			// SetText mueve el cursor al inicio; lo llevamos al final para
			// que el usuario pueda seguir escribiendo el año.
			entry.SetPosition(-1)
		}
	})
	return entry
}

// validarPeriodo comprueba que el texto tenga el formato MM/AAAA con un mes
// entre 01 y 12 y un año de cuatro dígitos.
func validarPeriodo(texto string) error {
	if len(texto) != 7 || texto[2] != '/' {
		return fmt.Errorf("use el formato MM/AAAA")
	}
	mes, err := strconv.Atoi(texto[:2])
	if err != nil || mes < 1 || mes > 12 {
		return fmt.Errorf("el mes debe estar entre 01 y 12")
	}
	anio, err := strconv.Atoi(texto[3:])
	if err != nil || anio < 1900 || anio > 9999 {
		return fmt.Errorf("el año debe tener 4 dígitos")
	}
	return nil
}

// formatearMoneda da formato argentino a un importe: punto para los miles y
// coma para los decimales (ej.: 150000.5 -> "150.000,50").
func formatearMoneda(valor float64) string {
	texto := fmt.Sprintf("%.2f", valor)
	partes := strings.SplitN(texto, ".", 2)
	entero := partes[0]
	decimal := "00"
	if len(partes) == 2 {
		decimal = partes[1]
	}

	signo := ""
	if strings.HasPrefix(entero, "-") {
		signo = "-"
		entero = entero[1:]
	}

	var b strings.Builder
	b.WriteString(signo)
	n := len(entero)
	for i, c := range entero {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	b.WriteByte(',')
	b.WriteString(decimal)
	return b.String()
}

// indiceCelda obtiene el índice del registro que muestra una celda del
// ColumnView. El modelo es un ListStore de StringObject con el índice.
func indiceCelda(cell *gtk.ColumnViewCell) (int, bool) {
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
	if idx < 0 || idx >= len(globalFacturas) {
		return 0, false
	}
	return idx, true
}

func crearFabricaTextual(win *gtk.Window, campo string) *gtk.ListItemFactory {
	factory := gtk.NewSignalListItemFactory()

	// La columna "AccionPagos" no muestra texto: agrega un botón por fila que
	// abre el detalle de los pagos individuales de la factura.
	if campo == "AccionPagos" {
		factory.ConnectSetup(func(obj *glib.Object) {
			cell := obj.Cast().(*gtk.ColumnViewCell)
			btn := gtk.NewButtonWithLabel("Ver")
			btn.SetHAlign(gtk.AlignCenter)
			btn.ConnectClicked(func() {
				if idx, ok := indiceCelda(cell); ok {
					mostrarPagosFactura(win, globalFacturas[idx])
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
			idx, ok := indiceCelda(cell)
			if !ok {
				return
			}
			f := globalFacturas[idx]
			if f.CantidadPagos > 0 {
				btn.SetLabel(fmt.Sprintf("Ver (%d)", f.CantidadPagos))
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
		case "Numero", "Alta", "Baja", "Importe", "ImportePago", "Saldo":
			// Las columnas numéricas se alinean a la derecha.
			label.SetXAlign(1)
			label.SetHExpand(true)
		case "Cuenta", "Periodo", "Vencimiento", "Pago":
			// Códigos y fechas se muestran centrados.
			label.SetXAlign(0.5)
			label.SetHExpand(true)
		default:
			label.SetXAlign(0) // Alineación a la izquierda
		}

		cell.SetChild(label)
	})

	factory.ConnectBind(func(obj *glib.Object) {
		cell := obj.Cast().(*gtk.ColumnViewCell)
		idx, ok := indiceCelda(cell)
		if !ok {
			return
		}

		f := globalFacturas[idx]
		child := cell.Child()
		label, ok := child.(*gtk.Label)
		if !ok {
			return
		}
		switch campo {
		case "Cuenta":
			label.SetText(f.Cuenta)
		case "NCuenta", "Nombre Cuenta":
			nombre := f.NombreCuenta
			if nombre == "" {
				nombre = f.Cuenta
			}
			label.SetText(nombre)
		case "Numero":
			label.SetText(strconv.Itoa(f.Numero))
		case "Periodo":
			label.SetText(f.Periodo)
		case "Alta":
			label.SetText(strconv.Itoa(f.Alta))
		case "Baja":
			label.SetText(strconv.Itoa(f.Baja))
		case "Importe":
			label.SetText(formatearMoneda(f.Importe))
		case "Vencimiento":
			label.SetText(f.FechaVencimiento)
		case "ImportePago":
			label.SetText(formatearMoneda(f.ImportePago))
		case "Saldo":
			label.SetText(formatearMoneda(f.Saldo))
		case "Pago":
			label.SetText(f.FechaPago)
		}
	})

	return &factory.ListItemFactory
}

// mostrarPagosFactura abre un diálogo con el detalle de los pagos individuales
// de una factura y su saldo.
func mostrarPagosFactura(win *gtk.Window, f *modelos.Factura) {
	pagos, err := dbCooperativa.ListarPagos(f.Id)
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudieron obtener los pagos: %v", err))
		return
	}

	dialog := gtk.NewWindow()
	dialog.SetApplication(win.Application())
	dialog.SetTitle(fmt.Sprintf("Pagos de la factura N° %d", f.Numero))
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
		"Cuenta: %s | Período: %s | Vencimiento: %s",
		f.NombreCuenta, f.Periodo, f.FechaVencimiento))
	encabezado.SetXAlign(0)
	box.Append(encabezado)

	if len(pagos) == 0 {
		box.Append(gtk.NewLabel("Esta factura no tiene pagos registrados."))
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

		for i, p := range pagos {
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
		"Importe factura: $ %s    Total pagado: $ %s    Saldo: $ %s",
		formatearMoneda(f.Importe), formatearMoneda(f.ImportePago), formatearMoneda(f.Saldo)))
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

// mostrarErrorCooperativa presenta un diálogo modal de error estándar.
func mostrarErrorCooperativa(win *gtk.Window, titulo, mensaje string) {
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

// primeraEtiqueta devuelve la primera GtkLabel que encuentra dentro de un
// widget. Se usa para acceder a la etiqueta interna de las cabeceras del
// ColumnView, que GTK no expone mediante una API pública.
func primeraEtiqueta(w gtk.Widgetter) *gtk.Label {
	if w == nil {
		return nil
	}
	if label, ok := w.(*gtk.Label); ok {
		return label
	}
	base := gtk.BaseWidget(w)
	if base == nil {
		return nil
	}
	for child := base.FirstChild(); child != nil; {
		if label := primeraEtiqueta(child); label != nil {
			return label
		}
		child = gtk.BaseWidget(child).NextSibling()
	}
	return nil
}

// llenarTablaCooperativa carga las facturas registradas en el ColumnView.
// alActualizar, si se indica, se invoca después de recargar los datos para que
// el resumen de importes quede sincronizado con la grilla.
func llenarTablaCooperativa(win *gtk.Window, store *gio.ListStore, tabla *gtk.ColumnView, alActualizar func()) {
	facturas, err := dbCooperativa.ListarFacturas()
	if err != nil {
		return
	}

	globalFacturas = make([]*modelos.Factura, len(facturas))
	for i := range facturas {
		globalFacturas[i] = &facturas[i]
	}

	store.RemoveAll()
	for i := range globalFacturas {
		strObj := gtk.NewStringObject(strconv.Itoa(i))
		store.Append(glib.BaseObject(strObj))
	}

	if alActualizar != nil {
		alActualizar()
	}
}

func NewCooperativa(contenedor *gtk.Box, win *gtk.Window, usuarioUM int) {
	store := gio.NewListStore(glib.TypeObject)
	sel := gtk.NewSingleSelection(store)
	sel.SetAutoselect(false)
	sel.SetCanUnselect(true)
	sel.SetSelected(gtk.InvalidListPosition)

	tabla := gtk.NewColumnView(sel)
	tabla.SetShowColumnSeparators(true)
	tabla.SetShowRowSeparators(true)

	// 1. Definición corregida del struct
	type ColumnaConfig struct {
		Titulo string
		Campo  string
		Expand bool
	}
	// 2. Inicialización consistente
	columnas := []ColumnaConfig{
		{"Cuenta", "Cuenta", false},
		{"NCuenta", "Nombre Cuenta", true},
		{"Número", "Numero", false},
		{"Período", "Periodo", false},
		{"Alta", "Alta", false},
		{"Baja", "Baja", false},
		{"Importe", "Importe", false},
		{"F.Vencimiento", "Vencimiento", false},
		{"Importe Pago", "ImportePago", false},
		{"Saldo", "Saldo", false},
		{"F.Pago", "Pago", false},
		{"Pagos", "AccionPagos", false},
	}

	for _, c := range columnas {
		col := gtk.NewColumnViewColumn(c.Titulo, crearFabricaTextual(win, c.Campo))
		col.SetExpand(c.Expand)
		col.SetResizable(true) // Permite redimensionar la columna arrastrando el borde de la cabecera
		tabla.AppendColumn(col)
	}

	// GTK no expone una API pública para alinear el título de una columna, por
	// eso se recorre el widget interno de la cabecera y se centran todos los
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

	// Resumen de la grilla: suma de las columnas Importe, Importe Pago y Saldo.
	lblResumen := gtk.NewLabel("")
	lblResumen.SetXAlign(0)
	lblResumen.SetMarginStart(5)
	lblResumen.SetMarginTop(5)
	lblResumen.AddCSSClass("text-primary")

	actualizarResumen := func() {
		var totalImporte, totalPago, totalSaldo float64
		for _, f := range globalFacturas {
			totalImporte += f.Importe
			totalPago += f.ImportePago
			totalSaldo += f.Saldo
		}
		lblResumen.SetText(fmt.Sprintf(
			"Facturas: %d    Importe: $ %s    Pago: $ %s    Saldo: $ %s",
			len(globalFacturas), formatearMoneda(totalImporte),
			formatearMoneda(totalPago), formatearMoneda(totalSaldo)))
	}

	llenarTablaCooperativa(win, store, tabla, actualizarResumen)

	// 3. Recomendación: Usar un ScrolledWindow para la tabla
	scroll := gtk.NewScrolledWindow()
	scroll.SetChild(tabla)
	scroll.SetVExpand(true)

	notebook := gtk.NewNotebook()

	gridFactura := gtk.NewGrid()
	gridFactura.SetMarginTop(10)
	gridFactura.SetMarginStart(20)
	gridFactura.SetRowSpacing(10)
	gridFactura.SetColumnSpacing(10)

	gridFactura.Attach(gtk.NewLabel("Nombre Cuenta:"), 0, 0, 1, 1)

	datosCuentas, _ := dbCooperativa.ObtenerCuentaContable()
	var opciones []string
	for _, c := range datosCuentas {
		opciones = append(opciones, fmt.Sprintf("%s - %s", c.Numero, c.Nombre))
	}

	dropdown := gtk.NewDropDownFromStrings(opciones)
	gridFactura.Attach(dropdown, 1, 0, 1, 1)

	txtNumeroFactura := entradas.NewNumerico("#.###")
	gridFactura.Attach(gtk.NewLabel("Número Factura:"), 0, 1, 1, 1)
	gridFactura.Attach(txtNumeroFactura.Object(), 1, 1, 1, 1)

	txtPeriodo := crearEntradaPeriodo()
	gridFactura.Attach(gtk.NewLabel("Período (MM/AAAA):"), 2, 1, 1, 1)
	gridFactura.Attach(txtPeriodo, 3, 1, 1, 1)

	txtBaja := entradas.NewNumerico("#.###")
	gridFactura.Attach(gtk.NewLabel("Baja Kw:"), 0, 3, 1, 1)
	gridFactura.Attach(txtBaja.Object(), 1, 3, 1, 1)

	txtAlta := entradas.NewNumerico("#.###")
	gridFactura.Attach(gtk.NewLabel("Alta Kw:"), 2, 3, 1, 1)
	gridFactura.Attach(txtAlta.Object(), 3, 3, 1, 1)

	// Función para actualizar estado de Baja Kw según la cuenta seleccionada
	actualizarBajaKw := func() {
		selected := dropdown.SelectedItem()
		if selected != nil {
			if strObj, ok := selected.Cast().(*gtk.StringObject); ok {
				textoSel := strObj.String()
				if textoSel[:10] == "1-04-00-01" {
					txtBaja.SetText("0")
					txtBaja.Object().SetSensitive(false)
				} else {
					txtBaja.Object().SetSensitive(true)
				}
			}
		}
	}

	glib.BaseObject(dropdown).NotifyProperty("selected-item", func() {
		actualizarBajaKw()
	})
	actualizarBajaKw()

	txtImporte := entradas.NewNumerico("#.###,00")
	gridFactura.Attach(gtk.NewLabel("Importe:"), 0, 4, 1, 1)
	gridFactura.Attach(txtImporte.Object(), 1, 4, 1, 1)

	fchVenc := entradas.NewFecha()
	gridFactura.Attach(gtk.NewLabel("F. Vencimiento:"), 2, 4, 1, 1)
	gridFactura.Attach(fchVenc, 3, 4, 1, 1)

	cmdAgregar := gtk.NewButtonWithLabel("Agregar")
	cmdAgregar.SetHAlign(gtk.AlignCenter)
	cmdAgregar.SetHExpand(false)
	gridFactura.Attach(cmdAgregar, 0, 5, 4, 1)

	tabPagos := NuevoTabPagosUnificado(win, usuarioUM)
	tabPagos.AlRegistrarPago = func() {
		// Volver a leer las facturas para reflejar el pago acumulado y la
		// fecha del último pago en la tabla principal.
		llenarTablaCooperativa(win, store, tabla, actualizarResumen)
	}

	cmdAgregar.ConnectClicked(func() {
		fechaVenc, _ := fchVenc.GetFechaDB()

		periodo := strings.TrimSpace(txtPeriodo.Text())
		if err := validarPeriodo(periodo); err != nil {
			mostrarErrorCooperativa(win, "Período inválido",
				fmt.Sprintf("El período \"%s\" no es válido: %v.", periodo, err))
			return
		}

		// Insertar la factura en la base de datos. Se usa FormatoDB porque
		// Text() devuelve el valor con separadores de miles y Atoi fallaría.
		numeroFactura, err := strconv.Atoi(txtNumeroFactura.FormatoDB())
		if err != nil {
			mostrarErrorCooperativa(win, "Número de factura inválido",
				"Debe ingresar un número de factura válido.")
			return
		}
		baja, _ := strconv.Atoi(txtBaja.FormatoDB())
		alta, _ := strconv.Atoi(txtAlta.FormatoDB())
		importe, _ := strconv.ParseFloat(txtImporte.FormatoDB(), 64)

		// Se toma la cuenta corriente desde la combo del formulario Factura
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

		if errInsert := dbCooperativa.AgregarFactura(modelos.Factura{
			Cuenta:           cuenta,
			Numero:           numeroFactura,
			Periodo:          periodo,
			Alta:             alta,
			Baja:             baja,
			Importe:          importe,
			FechaVencimiento: fechaVenc,
			UsuarioUM:        usuarioUM,
		}); errInsert != nil {
			mostrarErrorCooperativa(win, "Error al guardar",
				fmt.Sprintf("No se pudo registrar la factura: %v", errInsert))
			return
		}

		// Reset de los campos del formulario
		txtNumeroFactura.SetText("")
		txtPeriodo.SetText("")
		txtBaja.SetText("0")
		txtAlta.SetText("0")
		txtImporte.SetText("0")

		// Refrescar la tabla y el combo de facturas de la pestaña Pagos.
		llenarTablaCooperativa(win, store, tabla, actualizarResumen)
		tabPagos.actualizarComboFacturas(tabPagos.CuentaCorriente)
	})

	notebook.AppendPage(gridFactura, gtk.NewLabel("Factura"))

	// --- PESTAÑA 2: Espacio para otra ventana/vista ---
	notebook.AppendPage(tabPagos.Contenedor, gtk.NewLabel("Pagos"))

	// Añadir el formulario al contenedor principal
	vbox := gtk.NewBox(gtk.OrientationVertical, 0)
	vbox.Append(scroll)
	vbox.Append(lblResumen)
	vbox.Append(notebook)
	contenedor.Append(vbox)
}
