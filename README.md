# Finca 🌿

Sistema de gestión de escritorio escrito en **Go**, con interfaz gráfica **GTK 4** y base de datos **MySQL**.

> **Versión actual:** `v0.0.1`

> Usa los widgets reutilizables del paquete `entradas` de **[joseamadeo/appgtk](https://github.com/joseamadeo/appgtk)**.

---

## ✨ Características

### Pantallas

| Menú | Pantalla | Descripción |
|---|---|---|
| **Archivo** | Backup... | Volcado de la base con `mysqldump` |
| **Egreso** | Cooperativa | Alta de egresos de cooperativa: número de factura, importes, fecha de vencimiento y cuentas contables |
| **Egreso** | Gastos Varios | Registro de gastos varios y sus pagos |
| **Egreso** | Impuestos | Registro de impuestos y sus pagos |
| **Egreso** | Contador | Honorarios contables y sus pagos |
| **Egreso** | Trabajos Semanal | Trabajos de la finca, filtro por obrero y pestaña de pagos |
| **Informe** | Por Empleado | PDF con trabajos y totales de un obrero en un rango de fechas, con vista previa embebida |
| **Herramientas** | Usuarios | Alta, edición y baja de usuarios con contraseña |
| **Herramientas** | Cuentas | Plan de cuentas contables con tabla y alta de cuentas |
| **Herramientas** | Tarifas | Tarifas vigentes por cuenta y unidad |
| **Herramientas** | Obreros | Padrón de obreros (alta, edición y baja lógica) |

### Informes

El sub-menú **Informe → Por Empleado** permite elegir un rango de fechas y un obrero activo. Genera un PDF con el detalle de trabajos, importes, pagos y saldos, y lo muestra dentro de la aplicación con paginación y zoom. Los archivos se guardan en `Documentos\Informes Finca\`.

### Al iniciar

- **Login** con usuarios de la base de datos
- **Barra de estado** con el usuario logueado y el **reloj del servidor MySQL** (se actualiza cada minuto)
- **CSS embebido** (`style.css` con `go:embed`)

### Widgets reutilizables (de `appgtk/entradas`)

- **`Fecha`** — campo de fecha con calendario emergente, autoformato `DD/MM/AAAA`, validación Mín/Máx y estilos según validación.
- **`Numerico`** — campo numérico con formato de miles y decimales (`#.###,00`), normalización del portapapeles (formato argentino e internacional).
- **`NombrePropio`** — validación de nombres propios.
- **`CuentaContable`** — validación de cuenta contable.
- **`MiTabla[T]`** — tabla genérica para colecciones de cualquier tipo.
- **`CUIT`** — validación de CUIT.

---

## 🛠 Requisitos

**Para compilar:**

- [Go 1.27.2](https://go.dev/dl/) (o superior)
- GTK 4 y GLib de desarrollo con `pkg-config` (necesario por cgo/gotk4).
  En Windows la vía habitual es [MSYS2](https://www.msys2.org/):

  ```bash
  pacman -S mingw-w64-x86_64-gtk4 mingw-w64-x86_64-pkgconf mingw-w64-x86_64-poppler
  ```

- MySQL/MariaDB corriendo en `localhost`

**Para ejecutar:** hace falta el runtime de GTK 4 accesible (DLLs en el `PATH`, por ejemplo las de MSYS2).

---

## ⚙️ Configuración de la base de datos

La conexión está definida en [`db/conexion.go`](db/conexion.go):

```go
usuario := "root"
clave   := "total"
servidor := "localhost"
base    := "finca"
```

La base debe llamarse `finca` y estar accesible por TCP en `localhost:3306`.

> ⚠️ Estos valores están pensados para un entorno de desarrollo local.

---

## ▶️ Compilar y ejecutar

```bash
# Desarrollo (con consola de logs)
go run .

# Con logs de los drivers (stderr)
set DEBUG_MODE=true

# Ejecutable de distribución (sin ventana de consola)
go build -o finca.exe -ldflags="-H=windowsgui" main.go
```

---

## 📁 Estructura del proyecto

```
finca/
├── main.go               # Punto de entrada: app GTK, ventana principal, CSS, reloj
├── style.css             # Hoja de estilos (embebida con go:embed)
├── go.mod / go.sum
├── version/              # Constante de versión (v0.0.1)
├── db/                   # Capa de acceso a datos (MySQL)
│   ├── conexion.go       #   Singleton de conexión + transacciones + consultas
│   ├── backup.go         #   Volcado con mysqldump
│   ├── usuarios.go       #   ABM y autenticación
│   ├── cooperativa.go / gastosVarios.go / impuestos.go / contador.go
│   └── cuentas.go / tarifas.go / obreros.go / trabajos.go
├── modelos/              # Structs del dominio (trabajos, obreros, tarifas, egresos...)
├── pantallas/            # Pantallas GTK 4: menú, login, ABMs e informes
├── reportes/             # Generación de PDF con gofpdf
├── visorpdf/             # Visor PDF embebido con Poppler + Cairo
└── utils/                # Diálogos de mensaje reutilizables
```

---

## 📦 Dependencias

| Módulo | Uso |
|---|---|
| [`diamondburned/gotk4`](https://github.com/diamondburned/gotk4) | Bindings de GTK 4 |
| [`go-sql-driver/mysql`](https://github.com/go-sql-driver/mysql) | Driver de MySQL |
| [`joseamadeo/appgtk`](https://github.com/joseamadeo/appgtk) | Widgets de entrada reutilizables (`entradas/`) |
| [`jung-kurt/gofpdf`](https://github.com/jung-kurt/gofpdf) | Generación de PDF de informes |
| Poppler GLib (nativo, vía `pkg-config`) | Render del PDF en el visor embebido |

---

## 📄 Licencia

Proyecto personal. Consultar al autor respecto al uso y la distribución.
