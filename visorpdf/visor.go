// Package visorpdf muestra un archivo PDF dentro de una ventana GTK usando
// Poppler para renderizar las páginas sobre un GtkDrawingArea.
//
// La dependencia nativa se declara con pkg-config; en este proyecto se
// resuelve con poppler-glib de MSYS2/MinGW64.
package visorpdf

/*
#cgo pkg-config: poppler-glib
#include <poppler.h>
#include <stdint.h>
#include <stdlib.h>

// El contexto de Cairo llega desde gotk4 como uintptr; se convierte acá para
// no hacer en Go un casteo de uintptr a unsafe.Pointer.
static void renderPaginaC(PopplerPage *pagina, uintptr_t contexto) {
    poppler_page_render(pagina, (cairo_t *)contexto);
}
*/
import "C"

import (
	"fmt"
	"math"
	"net/url"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/diamondburned/gotk4/pkg/cairo"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

// Visor es un widget vertical con barra de herramientas y área de dibujo.
type Visor struct {
	*gtk.Box

	ruta   string
	pagina int
	total  int
	zoom   float64

	area         *gtk.DrawingArea
	lblPagina    *gtk.Label
	lblZoom      *gtk.Label
	btnAnterior  *gtk.Button
	btnSiguiente *gtk.Button
}

// New crea el visor y carga el archivo indicado. La ruta puede estar vacía
// mientras no se haya generado ningún informe.
func New(ruta string) (*Visor, error) {
	v := &Visor{zoom: 1}

	v.Box = gtk.NewBox(gtk.OrientationVertical, 6)
	v.Box.SetVExpand(true)
	v.Box.SetHExpand(true)

	barra := gtk.NewBox(gtk.OrientationHorizontal, 6)
	barra.SetMarginStart(6)
	barra.SetMarginEnd(6)
	barra.SetMarginTop(4)

	v.btnAnterior = gtk.NewButtonFromIconName("go-previous-symbolic")
	v.btnAnterior.SetTooltipText("Página anterior")
	v.btnAnterior.ConnectClicked(func() {
		if v.pagina > 0 {
			v.pagina--
			v.actualizarControles()
			v.area.QueueDraw()
		}
	})

	v.btnSiguiente = gtk.NewButtonFromIconName("go-next-symbolic")
	v.btnSiguiente.SetTooltipText("Página siguiente")
	v.btnSiguiente.ConnectClicked(func() {
		if v.pagina < v.total-1 {
			v.pagina++
			v.actualizarControles()
			v.area.QueueDraw()
		}
	})

	v.lblPagina = gtk.NewLabel("")
	v.lblPagina.SetHExpand(true)
	v.lblPagina.SetXAlign(0)

	btnMenos := gtk.NewButtonFromIconName("zoom-out-symbolic")
	btnMenos.SetTooltipText("Alejar")
	btnMenos.ConnectClicked(func() {
		v.zoom = math.Max(0.25, v.zoom/1.25)
		v.actualizarControles()
		v.area.QueueDraw()
	})

	btnMas := gtk.NewButtonFromIconName("zoom-in-symbolic")
	btnMas.SetTooltipText("Acercar")
	btnMas.ConnectClicked(func() {
		v.zoom = math.Min(4, v.zoom*1.25)
		v.actualizarControles()
		v.area.QueueDraw()
	})

	v.lblZoom = gtk.NewLabel("")

	barra.Append(v.btnAnterior)
	barra.Append(v.btnSiguiente)
	barra.Append(v.lblPagina)
	barra.Append(btnMenos)
	barra.Append(btnMas)
	barra.Append(v.lblZoom)
	v.Box.Append(barra)

	v.area = gtk.NewDrawingArea()
	v.area.SetHExpand(true)
	v.area.SetVExpand(true)
	v.area.SetDrawFunc(v.dibujar)
	v.Box.Append(v.area)

	if err := v.SetArchivo(ruta); err != nil {
		return nil, err
	}
	return v, nil
}

// SetArchivo reemplaza el documento mostrado y vuelve a la primera página.
func (v *Visor) SetArchivo(ruta string) error {
	v.ruta = ruta
	v.pagina = 0
	v.total = 0
	if strings.TrimSpace(ruta) != "" {
		v.total = cantidadPaginas(ruta)
		if v.total == 0 {
			return fmt.Errorf("no se pudo abrir el PDF generado: %s", ruta)
		}
	}
	v.actualizarControles()
	if v.area != nil {
		v.area.QueueDraw()
	}
	return nil
}

// Ruta devuelve el archivo que está mostrando el visor.
func (v *Visor) Ruta() string { return v.ruta }

func (v *Visor) actualizarControles() {
	if v.lblPagina == nil {
		return
	}
	if v.total == 0 {
		v.lblPagina.SetText("Sin documento")
	} else {
		v.lblPagina.SetText(fmt.Sprintf("Página %d de %d", v.pagina+1, v.total))
	}
	v.lblZoom.SetText(fmt.Sprintf("%d%%", int(math.Round(v.zoom*100))))
	v.btnAnterior.SetSensitive(v.pagina > 0)
	v.btnSiguiente.SetSensitive(v.total > 0 && v.pagina < v.total-1)
}

func (v *Visor) dibujar(_ *gtk.DrawingArea, cr *cairo.Context, ancho, alto int) {
	cr.SetSourceRGB(0.92, 0.92, 0.92)
	cr.Paint()

	if v.ruta == "" || v.total == 0 {
		return
	}

	anchoPagina, altoPagina := tamanoPagina(v.ruta, v.pagina)
	if anchoPagina <= 0 || altoPagina <= 0 {
		return
	}

	const margen = 12.0
	ajuste := math.Min(
		(float64(ancho)-2*margen)/anchoPagina,
		(float64(alto)-2*margen)/altoPagina,
	)
	if ajuste <= 0 {
		ajuste = 1
	}
	escala := ajuste * v.zoom

	cr.Save()
	cr.Translate(
		(float64(ancho)-anchoPagina*escala)/2,
		(float64(alto)-altoPagina*escala)/2,
	)
	cr.Scale(escala, escala)

	// Poppler pinta sobre el contexto tal como está, sin dibujar el fondo de
	// la hoja: se agrega un rectángulo blanco para que se vea el papel.
	cr.SetSourceRGB(1, 1, 1)
	cr.Rectangle(0, 0, anchoPagina, altoPagina)
	cr.Fill()

	if !renderPagina(v.ruta, v.pagina, cr) {
		cr.SetSourceRGB(0.7, 0, 0)
		cr.SelectFontFace("Sans", cairo.FontSlantNormal, cairo.FontWeightBold)
		cr.SetFontSize(12)
		cr.MoveTo(8, 20)
		cr.ShowText("No se pudo renderizar la página del PDF.")
	}
	cr.Restore()
}

func cantidadPaginas(ruta string) int {
	doc, err := abrirDocumento(ruta)
	if doc == nil {
		if err != nil {
			C.g_error_free(err)
		}
		return 0
	}
	defer C.g_object_unref(C.gpointer(doc))
	return int(C.poppler_document_get_n_pages(doc))
}

func tamanoPagina(ruta string, numero int) (float64, float64) {
	doc, err := abrirDocumento(ruta)
	if doc == nil {
		if err != nil {
			C.g_error_free(err)
		}
		return 0, 0
	}
	defer C.g_object_unref(C.gpointer(doc))

	pagina := C.poppler_document_get_page(doc, C.int(numero))
	if pagina == nil {
		return 0, 0
	}
	defer C.g_object_unref(C.gpointer(pagina))

	var ancho, alto C.double
	C.poppler_page_get_size(pagina, &ancho, &alto)
	return float64(ancho), float64(alto)
}

func renderPagina(ruta string, numero int, cr *cairo.Context) bool {
	doc, err := abrirDocumento(ruta)
	if doc == nil {
		if err != nil {
			C.g_error_free(err)
		}
		return false
	}
	defer C.g_object_unref(C.gpointer(doc))

	pagina := C.poppler_document_get_page(doc, C.int(numero))
	if pagina == nil {
		return false
	}
	defer C.g_object_unref(C.gpointer(pagina))

	C.renderPaginaC(pagina, C.uintptr_t(cr.Native()))
	return true
}

func abrirDocumento(ruta string) (*C.PopplerDocument, *C.GError) {
	uri := C.CString(uriArchivo(ruta))
	defer C.free(unsafe.Pointer(uri))

	var err *C.GError
	doc := C.poppler_document_new_from_file(uri, nil, &err)
	return doc, err
}

// uriArchivo convierte una ruta de Windows (o de Unix) en una file:// URI
// válida, escapando espacios y otros caracteres especiales.
func uriArchivo(ruta string) string {
	abs, err := filepath.Abs(ruta)
	if err != nil {
		abs = ruta
	}
	abs = strings.ReplaceAll(abs, "\\", "/")
	if !strings.HasPrefix(abs, "/") {
		abs = "/" + abs
	}
	return (&url.URL{Scheme: "file", Path: abs}).String()
}
