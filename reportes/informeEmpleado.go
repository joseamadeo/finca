// Package reportes concentra la generación de documentos PDF de la finca.
// Las pantallas solo preparan los datos y le entregan la ruta de destino.
package reportes

import (
	"finca/modelos"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
)

const (
	anchoA4        = 210.0
	altoA4         = 297.0
	margenLateral  = 10.0
	margenSuperior = 12.0
	margenInferior = 18.0
	alturaFila     = 9.0
)

// TotalesInforme resume las columnas numéricas del informe.
type TotalesInforme struct {
	Cantidad float64
	Importe  float64
	Pagado   float64
	Saldo    float64
}

// FiltrarTrabajos devuelve los trabajos del obrero indicados dentro del
// rango inclusivo de fechas. Las fechas de modelos.Trabajo vienen en
// DD/MM/AAAA, por eso se normalizan antes de compararlas.
func FiltrarTrabajos(trabajos []modelos.Trabajo, idObrero int, desde, hasta time.Time) []modelos.Trabajo {
	desdeDia := fechaSinHora(desde)
	hastaDia := fechaSinHora(hasta)

	var resultado []modelos.Trabajo
	for _, t := range trabajos {
		if t.IdObrero != idObrero {
			continue
		}
		fecha, err := time.Parse("02/01/2006", t.Fecha)
		if err != nil {
			continue
		}
		dia := fechaSinHora(fecha)
		if dia.Before(desdeDia) || dia.After(hastaDia) {
			continue
		}
		resultado = append(resultado, t)
	}

	// ListarTrabajos ya ordena, pero el informe no depende de ese detalle de
	// implementación: aplica el mismo criterio para que el PDF sea estable.
	sort.SliceStable(resultado, func(i, j int) bool {
		fi, _ := time.Parse("02/01/2006", resultado[i].Fecha)
		fj, _ := time.Parse("02/01/2006", resultado[j].Fecha)
		if !fi.Equal(fj) {
			return fi.Before(fj)
		}
		if resultado[i].Cuenta != resultado[j].Cuenta {
			return resultado[i].Cuenta < resultado[j].Cuenta
		}
		return resultado[i].Id < resultado[j].Id
	})

	return resultado
}

// CalcularTotales suma las columnas numéricas de los trabajos ya filtrados.
func CalcularTotales(trabajos []modelos.Trabajo) TotalesInforme {
	var totales TotalesInforme
	for _, t := range trabajos {
		totales.Cantidad += t.Cantidad
		totales.Importe += t.Importe
		totales.Pagado += t.ImportePago()
		totales.Saldo += t.Saldo()
	}
	return totales
}

// GenerarInformePorEmpleado escribe un PDF con el detalle de los trabajos
// recibidos (deben estar ya filtrados para el obrero y el período) y sus
// totales. Devuelve la ruta del archivo para que la pantalla pueda mostrarlo
// en el visor embebido.
func GenerarInformePorEmpleado(destino string, obrero modelos.Obrero, desde, hasta time.Time, trabajos []modelos.Trabajo) (string, error) {
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return "", fmt.Errorf("no se pudo crear la carpeta de informes: %w", err)
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("Informe de trabajos por empleado", false)
	pdf.SetSubject("Detalle de trabajos y pagos por empleado", false)
	pdf.SetAuthor("Finca", false)
	pdf.SetCreator("Finca - Informes", false)
	pdf.SetMargins(margenLateral, margenSuperior, margenLateral)
	// El salto de página se controla a mano para repetir la cabecera de la
	// tabla: el salto automático de gofpdf no la redibuja.
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetHeaderFunc(func() { dibujarEncabezado(pdf, obrero, desde, hasta) })
	pdf.SetFooterFunc(func() { dibujarPie(pdf) })

	pdf.AddPage()
	dibujarCabeceraTabla(pdf)

	limite := altoA4 - margenInferior
	for _, t := range trabajos {
		if pdf.GetY()+alturaFila > limite {
			pdf.AddPage()
			dibujarCabeceraTabla(pdf)
		}
		dibujarFila(pdf, t)
	}

	totales := CalcularTotales(trabajos)
	if pdf.GetY()+alturaFila > limite {
		pdf.AddPage()
		dibujarCabeceraTabla(pdf)
	}
	dibujarTotales(pdf, totales)

	if len(trabajos) == 0 {
		pdf.SetFont("Arial", "I", 9)
		pdf.CellFormat(0, 8, latin1("No hay trabajos en el período seleccionado."), "", 1, "C", false, 0, "")
	}

	if err := pdf.OutputFileAndClose(destino); err != nil {
		return "", fmt.Errorf("no se pudo escribir el PDF: %w", err)
	}
	return destino, nil
}

func dibujarEncabezado(pdf *gofpdf.Fpdf, obrero modelos.Obrero, desde, hasta time.Time) {
	pdf.SetTextColor(30, 60, 90)
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(0, 9, latin1("INFORME DE TRABAJOS POR EMPLEADO"), "", 1, "C", false, 0, "")

	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("Arial", "B", 9)
	pdf.CellFormat(0, 6, latin1("Empleado: "+obrero.Nombre), "", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 9)
	if strings.TrimSpace(obrero.Cuit) != "" {
		pdf.CellFormat(0, 5, latin1("CUIT/CUIL: "+obrero.Cuit), "", 1, "L", false, 0, "")
	}
	pdf.CellFormat(0, 5, latin1(fmt.Sprintf("Período: %s al %s", desde.Format("02/01/2006"), hasta.Format("02/01/2006"))), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, latin1("Emitido: "+time.Now().Format("02/01/2006 15:04")), "", 1, "L", false, 0, "")

	y := pdf.GetY() + 2
	pdf.SetDrawColor(180, 180, 180)
	pdf.Line(margenLateral, y, anchoA4-margenLateral, y)
	pdf.SetXY(margenLateral, y+3)
}

func dibujarPie(pdf *gofpdf.Fpdf) {
	y := altoA4 - margenInferior + 4
	pdf.SetDrawColor(180, 180, 180)
	pdf.Line(margenLateral, y, anchoA4-margenLateral, y)
	pdf.SetTextColor(90, 90, 90)
	pdf.SetFont("Arial", "", 8)
	pdf.SetXY(margenLateral, y+1)
	pdf.CellFormat(95, 5, latin1("Finca - Informe generado automáticamente"), "0", 0, "L", false, 0, "")
	pdf.CellFormat(95, 5, latin1(fmt.Sprintf("Página %d", pdf.PageNo())), "0", 0, "R", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
}

func dibujarCabeceraTabla(pdf *gofpdf.Fpdf) {
	pdf.SetFillColor(225, 231, 238)
	pdf.SetTextColor(20, 40, 70)
	pdf.SetFont("Arial", "B", 7.5)
	pdf.CellFormat(20, 8, latin1("Fecha"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(35, 8, latin1("Cuenta"), "1", 0, "L", true, 0, "")
	pdf.CellFormat(50, 8, latin1("Detalle"), "1", 0, "L", true, 0, "")
	pdf.CellFormat(15, 8, latin1("Cant."), "1", 0, "R", true, 0, "")
	pdf.CellFormat(24, 8, latin1("Importe"), "1", 0, "R", true, 0, "")
	pdf.CellFormat(23, 8, latin1("Pagado"), "1", 0, "R", true, 0, "")
	pdf.CellFormat(23, 8, latin1("Saldo"), "1", 1, "R", true, 0, "")
	pdf.SetTextColor(0, 0, 0)
}

func dibujarFila(pdf *gofpdf.Fpdf, t modelos.Trabajo) {
	pdf.SetFont("Arial", "", 7.5)
	pdf.CellFormat(20, alturaFila, latin1(t.Fecha), "1", 0, "C", false, 0, "")

	cuenta := latin1(t.Cuenta)
	if strings.TrimSpace(t.NombreCuenta) != "" {
		cuenta += "\n" + recortar(pdf, latin1(t.NombreCuenta), 33)
	}
	pdf.CellFormat(35, alturaFila, cuenta, "1", 0, "L", false, 0, "")
	pdf.CellFormat(50, alturaFila, recortar(pdf, latin1(t.Detalle), 48), "1", 0, "L", false, 0, "")
	pdf.CellFormat(15, alturaFila, formatearNumero(t.Cantidad), "1", 0, "R", false, 0, "")
	pdf.CellFormat(24, alturaFila, FormatearMoneda(t.Importe), "1", 0, "R", false, 0, "")
	pdf.CellFormat(23, alturaFila, FormatearMoneda(t.ImportePago()), "1", 0, "R", false, 0, "")

	saldo := t.Saldo()
	if saldo < -0.005 {
		pdf.SetTextColor(170, 30, 30)
	}
	pdf.CellFormat(23, alturaFila, FormatearMoneda(saldo), "1", 1, "R", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
}

func dibujarTotales(pdf *gofpdf.Fpdf, totales TotalesInforme) {
	pdf.SetFillColor(238, 238, 238)
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(105, alturaFila, latin1("TOTAL"), "1", 0, "R", true, 0, "")
	pdf.CellFormat(15, alturaFila, formatearNumero(totales.Cantidad), "1", 0, "R", true, 0, "")
	pdf.CellFormat(24, alturaFila, FormatearMoneda(totales.Importe), "1", 0, "R", true, 0, "")
	pdf.CellFormat(23, alturaFila, FormatearMoneda(totales.Pagado), "1", 0, "R", true, 0, "")
	pdf.CellFormat(23, alturaFila, FormatearMoneda(totales.Saldo), "1", 1, "R", true, 0, "")
}

func fechaSinHora(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// recortar ajusta el texto al ancho disponible usando la fuente actual.
// El texto ya viene en Latin-1 (ver latin1), por eso se recorre por bytes.
func recortar(pdf *gofpdf.Fpdf, texto string, ancho float64) string {
	if pdf.GetStringWidth(texto) <= ancho {
		return texto
	}
	const suspension = "..."
	ancho -= pdf.GetStringWidth(suspension)
	resultado := ""
	for i := 0; i < len(texto); i++ {
		candidato := texto[:i+1]
		if pdf.GetStringWidth(candidato) > ancho {
			break
		}
		resultado = candidato
	}
	return resultado + suspension
}

// latin1 convierte a la codificación que usan las fuentes tipográficas
// incluidas en gofpdf. Los caracteres fuera de Latin-1 se sustituyen.
func latin1(texto string) string {
	var b strings.Builder
	for _, r := range texto {
		if r >= 0 && r <= 255 {
			b.WriteByte(byte(r))
		} else {
			b.WriteByte('?')
		}
	}
	return b.String()
}

// FormatearMoneda aplica el criterio del proyecto (puntos de miles y coma
// decimal) para mostrar importes en pantalla y en el PDF.
func FormatearMoneda(valor float64) string {
	return formatearNumero(valor)
}

// formatearNumero usa el criterio del proyecto: puntos de miles y coma
// decimal, sin símbolo de moneda para no asumir una divisa.
func formatearNumero(valor float64) string {
	negativo := valor < 0
	if negativo {
		valor = -valor
	}
	partes := strings.Split(fmt.Sprintf("%.2f", valor), ".")
	entero := partes[0]
	var conPuntos strings.Builder
	for i, r := range entero {
		if i > 0 && (len(entero)-i)%3 == 0 {
			conPuntos.WriteByte('.')
		}
		conPuntos.WriteRune(r)
	}
	resultado := conPuntos.String() + "," + partes[1]
	if negativo {
		return "-" + resultado
	}
	return resultado
}
