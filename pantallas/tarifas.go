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

var dbTarifas, _ = db.NewDBTarifas()

// todasLasTarifas son todas las filas leídas desde la base. globalTarifas
// mantiene solo las que muestra la tabla después de aplicar el filtro por
// cuenta (ver aplicarFiltroTarifas).
var todasLasTarifas []*modelos.Tarifa
var globalTarifas []*modelos.Tarifa

// filtroCuentaTarifas es el número de cuenta elegido en el combo del título.
// Vacío significa "Todas".
var filtroCuentaTarifas string

// nombresCuentasTarifa traduce el número de cuenta al nombre para la columna
// "Nombre" de la grilla.
var nombresCuentasTarifa = map[string]string{}

// esCuentaTrabajo filtra las cuentas imputables de los tres rubros de trabajo.
// Lo usan tanto el combo del título como el del formulario.
func esCuentaTrabajo(c *db.DBCuentas) bool {
	if !c.Imputable {
		return false
	}
	return strings.HasPrefix(c.Numero, "1-01-") ||
		strings.HasPrefix(c.Numero, "1-02-") ||
		strings.HasPrefix(c.Numero, "1-03-")
}

// aplicarFiltroTarifas recarga el ColumnView con las tarifas de la cuenta
// elegida. Como el modelo guarda índices en globalTarifas, las celdas y la
// selección siguen apuntando a las filas visibles.
func aplicarFiltroTarifas(store *gio.ListStore, sel *gtk.SingleSelection) {
	globalTarifas = nil
	for _, t := range todasLasTarifas {
		if filtroCuentaTarifas != "" && t.Cuenta != filtroCuentaTarifas {
			continue
		}
		globalTarifas = append(globalTarifas, t)
	}

	sel.SetSelected(gtk.InvalidListPosition)
	store.RemoveAll()
	for i := range globalTarifas {
		strObj := gtk.NewStringObject(strconv.Itoa(i))
		store.Append(glib.BaseObject(strObj))
	}
}

// indiceCeldaTarifa obtiene el índice del registro que muestra una celda del
// ColumnView. El modelo es un ListStore de StringObject con el índice.
func indiceCeldaTarifa(cell *gtk.ColumnViewCell) (int, bool) {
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
	if idx < 0 || idx >= len(globalTarifas) {
		return 0, false
	}
	return idx, true
}

// crearFabricaTarifa arma la fábrica de celdas para cada columna de la tabla.
func crearFabricaTarifa(campo string) *gtk.ListItemFactory {
	factory := gtk.NewSignalListItemFactory()

	factory.ConnectSetup(func(obj *glib.Object) {
		cell := obj.Cast().(*gtk.ColumnViewCell)
		label := gtk.NewLabel("")

		switch campo {
		case "Importe":
			// Las columnas numéricas se alinean a la derecha.
			label.SetXAlign(1)
			label.SetHExpand(true)
		case "Unidad", "Cuenta", "Desde":
			// Unidades, cuentas y fechas se muestran centrados.
			label.SetXAlign(0.5)
			label.SetHExpand(true)
		default:
			label.SetXAlign(0)
			label.SetHExpand(true)
		}

		cell.SetChild(label)
	})

	factory.ConnectBind(func(obj *glib.Object) {
		cell := obj.Cast().(*gtk.ColumnViewCell)
		idx, ok := indiceCeldaTarifa(cell)
		if !ok {
			return
		}

		reg := globalTarifas[idx]
		label, ok := cell.Child().(*gtk.Label)
		if !ok {
			return
		}

		switch campo {
		case "Unidad":
			label.SetText(reg.Unidad)
		case "Cuenta":
			if reg.Cuenta == "" {
				label.SetText("Genérica")
			} else {
				label.SetText(reg.Cuenta)
			}
		case "Nombre":
			if reg.Cuenta == "" {
				label.SetText("Genérica")
			} else if nombre, ok := nombresCuentasTarifa[reg.Cuenta]; ok {
				label.SetText(nombre)
			} else {
				label.SetText(reg.Cuenta)
			}
		case "Desde":
			label.SetText(reg.Desde)
		case "Importe":
			label.SetText(formatearMoneda(reg.Importe))
		}
	})

	return &factory.ListItemFactory
}

// llenarTablaTarifas vuelve a leer las tarifas desde la base, respeta el
// filtro por cuenta y carga las filas en el ColumnView.
func llenarTablaTarifas(win *gtk.Window, store *gio.ListStore, sel *gtk.SingleSelection) {
	if dbTarifas == nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			"No se pudo conectar con la base de datos.")
		return
	}

	tarifas, err := dbTarifas.ListarTarifas()
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudieron obtener las tarifas: %v", err))
		return
	}

	todasLasTarifas = make([]*modelos.Tarifa, len(tarifas))
	for i := range tarifas {
		todasLasTarifas[i] = &tarifas[i]
	}

	aplicarFiltroTarifas(store, sel)
}

// NewTarifas muestra la pantalla de Tarifas: la tabla con los precios por
// unidad de trabajo y cuenta (ordenados por fecha de vigencia y cuenta), con
// un combo junto al título para filtrar por cuenta, y el formulario para
// agregar un precio nuevo o modificar el seleccionado.
func NewTarifas(contenedor *gtk.Box, win *gtk.Window, usuarioUM int) {
	store := gio.NewListStore(glib.TypeObject)
	sel := gtk.NewSingleSelection(store)
	sel.SetAutoselect(false)
	sel.SetCanUnselect(true)
	sel.SetSelected(gtk.InvalidListPosition)

	tabla := gtk.NewColumnView(sel)
	tabla.SetShowColumnSeparators(true)
	tabla.SetShowRowSeparators(true)

	// Las cuentas se leen una sola vez. El mapa se usa para mostrar el nombre
	// en la grilla; ambos combos ofrecen solo las cuentas imputables de los
	// rubros de trabajo.
	listaCuentas, err := dbCuentas.ListaCuentas()
	if err != nil {
		mostrarErrorCooperativa(win, "Error de conexión",
			fmt.Sprintf("No se pudieron obtener las cuentas: %v", err))
	} else {
		for _, c := range listaCuentas {
			nombresCuentasTarifa[c.Numero] = c.Nombre
		}
	}

	cuentasFiltro := []string{""}
	opcionesFiltro := []string{"Todas"}
	for _, c := range listaCuentas {
		if !esCuentaTrabajo(c) {
			continue
		}
		cuentasFiltro = append(cuentasFiltro, c.Numero)
		opcionesFiltro = append(opcionesFiltro, fmt.Sprintf("%s - %s", c.Numero, c.Nombre))
	}
	ddFiltro := gtk.NewDropDownFromStrings(opcionesFiltro)
	ddFiltro.SetTooltipText("Filtrar por cuenta")
	ddFiltro.SetSelected(0)

	// 1. Definición de las columnas de la tabla.
	type ColumnaConfig struct {
		Titulo string
		Campo  string
		Expand bool
	}
	columnas := []ColumnaConfig{
		{"Unidad", "Unidad", true},
		{"Cuenta", "Cuenta", false},
		{"Nombre", "Nombre", true},
		{"Desde", "Desde", false},
		{"Importe ($)", "Importe", false},
	}

	for _, c := range columnas {
		col := gtk.NewColumnViewColumn(c.Titulo, crearFabricaTarifa(c.Campo))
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

	llenarTablaTarifas(win, store, sel)

	scroll := gtk.NewScrolledWindow()
	scroll.SetChild(tabla)
	scroll.SetVExpand(true)
	scroll.SetMinContentHeight(260)

	// 2. Título de la pantalla y combo de filtro a su derecha.
	lblTitulo := gtk.NewLabel("")
	lblTitulo.SetMarkup("<b>Tarifas por unidad de trabajo</b>")
	lblTitulo.SetXAlign(0)
	lblTitulo.SetMarginStart(5)
	lblTitulo.SetHExpand(true)

	boxTitulo := gtk.NewBox(gtk.OrientationHorizontal, 10)
	boxTitulo.Append(lblTitulo)
	boxTitulo.Append(ddFiltro)

	// 3. Resumen de la tabla.
	lblResumen := gtk.NewLabel("")
	lblResumen.SetXAlign(0)
	lblResumen.SetMarginStart(5)
	lblResumen.AddCSSClass("text-primary")

	actualizarResumen := func() {
		unidades := make(map[string]bool)
		for _, t := range globalTarifas {
			unidades[t.Unidad] = true
		}
		lblResumen.SetText(fmt.Sprintf(
			"Precios visibles: %d de %d    Unidades: %d",
			len(globalTarifas), len(todasLasTarifas), len(unidades)))
	}
	actualizarResumen()

	// Cambiar la cuenta del combo filtra la grilla y actualiza el resumen.
	glib.BaseObject(ddFiltro).NotifyProperty("selected-item", func() {
		pos := int(ddFiltro.Selected())
		if pos < 0 || pos >= len(cuentasFiltro) {
			pos = 0
		}
		filtroCuentaTarifas = cuentasFiltro[pos]
		aplicarFiltroTarifas(store, sel)
		actualizarResumen()
	})

	// 4. Formulario de alta y modificación.
	unidades := make([]string, len(modelos.UnidadesTarifa))
	copy(unidades, modelos.UnidadesTarifa)

	// El primer valor es la tarifa genérica que dejaron las filas históricas:
	// sirve para cualquier cuenta de la misma unidad. El resto son solo las
	// cuentas imputables de los tres rubros de trabajo.
	cuentasTarifa := []string{""}
	opcionesCuenta := []string{"Genérica (sin cuenta)"}
	for _, c := range listaCuentas {
		if !esCuentaTrabajo(c) {
			continue
		}
		cuentasTarifa = append(cuentasTarifa, c.Numero)
		opcionesCuenta = append(opcionesCuenta, fmt.Sprintf("%s - %s", c.Numero, c.Nombre))
	}
	ddCuenta := gtk.NewDropDownFromStrings(opcionesCuenta)
	ddCuenta.SetHExpand(true)
	ddCuenta.SetSelected(0)

	txtFecha := entradas.NewFecha()
	_ = txtFecha.SetFecha(time.Now().Format("02/01/2006"))

	txtImporte := entradas.NewNumerico("#.###,00")
	txtImporte.SetPlaceholderText("0,00")

	ddUnidad := gtk.NewDropDownFromStrings(unidades)
	ddUnidad.SetHExpand(true)

	// Las etiquetas se alinean a la derecha para que queden pegadas a sus
	// controles y las columnas de la grilla queden parejas.
	etiqueta := func(texto string) *gtk.Label {
		lbl := gtk.NewLabel(texto)
		lbl.SetHAlign(gtk.AlignEnd)
		return lbl
	}

	grid := gtk.NewGrid()
	grid.SetRowSpacing(10)
	grid.SetColumnSpacing(10)

	grid.Attach(etiqueta("Unidad:"), 0, 0, 1, 1)
	grid.Attach(ddUnidad, 1, 0, 1, 1)

	grid.Attach(etiqueta("Cuenta:"), 0, 1, 1, 1)
	grid.Attach(ddCuenta, 1, 1, 1, 1)

	grid.Attach(etiqueta("Vigente desde:"), 0, 2, 1, 1)
	grid.Attach(txtFecha, 1, 2, 1, 1)

	grid.Attach(etiqueta("Importe ($):"), 0, 3, 1, 1)
	grid.Attach(txtImporte.Object(), 1, 3, 1, 1)

	btnGuardar := gtk.NewButtonWithLabel("Guardar Nuevo")
	btnGuardar.AddCSSClass("suggested-action")
	btnLimpiar := gtk.NewButtonWithLabel("Nuevo / Limpiar")

	boxAcciones := gtk.NewBox(gtk.OrientationHorizontal, 10)
	boxAcciones.Append(btnGuardar)
	boxAcciones.Append(btnLimpiar)
	grid.Attach(boxAcciones, 1, 4, 1, 1)

	formBox := gtk.NewBox(gtk.OrientationVertical, 10)
	formBox.SetMarginTop(10)
	formBox.SetMarginBottom(10)
	formBox.SetMarginStart(10)
	formBox.SetMarginEnd(10)
	formBox.Append(grid)

	// tarifaEnEdicion guarda el registro seleccionado; nil significa que el
	// formulario está en modo alta.
	var tarifaEnEdicion *modelos.Tarifa

	limpiarFormulario := func() {
		tarifaEnEdicion = nil
		sel.SetSelected(gtk.InvalidListPosition)
		ddUnidad.SetSelected(0)
		ddCuenta.SetSelected(0)
		_ = txtFecha.SetFecha(time.Now().Format("02/01/2006"))
		txtImporte.SetText("")
		btnGuardar.SetLabel("Guardar Nuevo")
	}

	// Al seleccionar una fila de la tabla se carga en el formulario para
	// modificarla.
	sel.ConnectSelectionChanged(func(pos uint, nItems uint) {
		if pos == gtk.InvalidListPosition {
			return
		}
		obj := sel.Item(pos)
		if obj == nil {
			return
		}
		strObj, ok := obj.Cast().(*gtk.StringObject)
		if !ok {
			return
		}
		idx, err := strconv.Atoi(strObj.String())
		if err != nil || idx < 0 || idx >= len(globalTarifas) {
			return
		}

		t := globalTarifas[idx]
		tarifaEnEdicion = t

		// Unidad en el combo.
		for i, u := range unidades {
			if u == t.Unidad {
				ddUnidad.SetSelected(uint(i))
				break
			}
		}

		// Cuenta en el combo. Las tarifas históricas no tienen cuenta y
		// quedan seleccionadas como genéricas.
		ddCuenta.SetSelected(0)
		for i, c := range cuentasTarifa {
			if c == t.Cuenta {
				ddCuenta.SetSelected(uint(i))
				break
			}
		}

		_ = txtFecha.SetFecha(t.Desde)
		// SetText espera el decimal con coma, porque interpreta el punto como
		// separador de miles.
		txtImporte.SetText(strings.ReplaceAll(fmt.Sprintf("%.2f", t.Importe), ".", ","))
		btnGuardar.SetLabel("Guardar Seleccionada")
	})

	btnLimpiar.ConnectClicked(func() {
		limpiarFormulario()
	})

	// 5. Evento del botón Guardar: inserta el precio nuevo o actualiza el
	// seleccionado.
	btnGuardar.ConnectClicked(func() {
		posUnidad := ddUnidad.Selected()
		if posUnidad == gtk.InvalidListPosition || int(posUnidad) >= len(unidades) {
			mostrarErrorCooperativa(win, "Faltan datos",
				"Seleccione la unidad de trabajo del precio.")
			return
		}
		unidad := unidades[posUnidad]

		posCuenta := int(ddCuenta.Selected())
		if posCuenta < 0 || posCuenta >= len(cuentasTarifa) {
			posCuenta = 0
		}
		cuenta := cuentasTarifa[posCuenta]

		fecha, err := txtFecha.GetFecha()
		if err != nil {
			mostrarErrorCooperativa(win, "Fecha inválida",
				"Ingrese la fecha de vigencia en formato DD/MM/AAAA.")
			return
		}

		importe, err := strconv.ParseFloat(txtImporte.FormatoDB(), 64)
		if err != nil || importe <= 0 {
			mostrarErrorCooperativa(win, "Importe inválido",
				"Ingrese un importe mayor a cero.")
			return
		}

		if dbTarifas == nil {
			mostrarErrorCooperativa(win, "Error de conexión",
				"No se pudo conectar con la base de datos.")
			return
		}

		// El año no se guarda: se obtiene con YEAR(desde) cuando hace falta.
		nueva := modelos.Tarifa{
			Desde:     fecha.Format("02/01/2006"),
			Importe:   importe,
			Unidad:    unidad,
			Cuenta:    cuenta,
			UsuarioUM: usuarioUM,
		}

		var errGuardar error
		accion := "guardar el precio"
		if tarifaEnEdicion == nil {
			_, errGuardar = dbTarifas.AgregarTarifa(nueva)
		} else {
			nueva.Id = tarifaEnEdicion.Id
			errGuardar = dbTarifas.ModificarTarifa(nueva)
			accion = "modificar el precio"
		}

		if errGuardar != nil {
			titulo := "Error al guardar"
			msg := fmt.Sprintf("No se pudo %s: %v", accion, errGuardar)
			// La tabla tarifas tiene una clave única por cuenta, unidad,
			// fecha e importe: si ya hay un precio igual se avisa en lugar
			// de mostrar el error crudo de MySQL.
			if strings.Contains(errGuardar.Error(), "Duplicate entry") {
				titulo = "Precio ya existente"
				msg = "Ya hay un precio para esa cuenta y unidad que empieza en esa fecha con ese importe.\n" +
					"Modifique la cuenta, la fecha, la unidad o el importe para poder guardarlo."
			}
			mostrarErrorCooperativa(win, titulo, msg)
			return
		}

		// Volver a leer la tabla desde la base, respetando el filtro, y
		// refrescar el resumen.
		llenarTablaTarifas(win, store, sel)
		actualizarResumen()
		limpiarFormulario()
	})

	// 6. Contenedor principal de la pantalla.
	vbox := gtk.NewBox(gtk.OrientationVertical, 10)
	vbox.SetMarginTop(10)
	vbox.SetMarginBottom(10)
	vbox.SetMarginStart(10)
	vbox.SetMarginEnd(10)
	vbox.Append(boxTitulo)
	vbox.Append(scroll)
	vbox.Append(lblResumen)
	vbox.Append(gtk.NewSeparator(gtk.OrientationHorizontal))
	vbox.Append(formBox)
	contenedor.Append(vbox)
}
