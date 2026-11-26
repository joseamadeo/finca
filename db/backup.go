package db

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// RutaBackupPorDefecto devuelve el directorio desde el que se ejecuta la
// aplicación. Es el destino inicial que se muestra en el diálogo de backup.
func RutaBackupPorDefecto() string {
	carpeta, err := os.Getwd()
	if err != nil || strings.TrimSpace(carpeta) == "" {
		return "."
	}
	return carpeta
}

// CrearBackup genera un volcado SQL de la base en la carpeta indicada y
// devuelve la ruta completa del archivo creado.
func CrearBackup(carpeta string) (string, error) {
	carpeta = strings.TrimSpace(carpeta)
	if carpeta == "" {
		carpeta = RutaBackupPorDefecto()
	}

	if err := os.MkdirAll(carpeta, 0755); err != nil {
		return "", fmt.Errorf("no se pudo crear/acceder a la carpeta de destino: %v", err)
	}

	herramienta, err := buscarMysqldump()
	if err != nil {
		return "", err
	}

	ruta := rutaBackupNueva(carpeta, time.Now())

	args := []string{
		"--host=" + dbServidor,
		"--user=" + dbUsuario,
		"--password=" + dbClave,
		"--databases", dbBase,
		"--add-drop-database",
		"--add-drop-table",
		"--routines",
		"--events",
		"--triggers",
		"--result-file=" + ruta,
	}

	cmd := exec.Command(herramienta, args...)
	salida, err := cmd.CombinedOutput()
	if err != nil {
		os.Remove(ruta)
		mensaje := strings.TrimSpace(string(salida))
		if mensaje == "" {
			return "", fmt.Errorf("mysqldump terminó con error: %v", err)
		}
		return "", fmt.Errorf("mysqldump terminó con error: %v\n%s", err, mensaje)
	}

	info, err := os.Stat(ruta)
	if err != nil {
		return "", fmt.Errorf("no se pudo verificar el archivo de backup: %v", err)
	}
	if info.Size() == 0 {
		os.Remove(ruta)
		return "", fmt.Errorf("mysqldump generó un archivo vacío")
	}

	return ruta, nil
}

func rutaBackupNueva(carpeta string, ahora time.Time) string {
	base := fmt.Sprintf("finca_backup_%s", ahora.Format("20060102_150405"))
	ruta := filepath.Join(carpeta, base+".sql")
	for n := 2; ; n++ {
		if _, err := os.Stat(ruta); os.IsNotExist(err) {
			return ruta
		}
		ruta = filepath.Join(carpeta, fmt.Sprintf("%s_%d.sql", base, n))
	}
}

func buscarMysqldump() (string, error) {
	if configurado := strings.TrimSpace(os.Getenv("FINCA_MYSQLDUMP")); configurado != "" {
		if esArchivo(configurado) {
			return configurado, nil
		}
		return "", fmt.Errorf("FINCA_MYSQLDUMP apunta a un archivo inexistente: %s", configurado)
	}

	if ruta, err := exec.LookPath("mysqldump"); err == nil {
		return ruta, nil
	}

	for _, candidato := range candidatosMysqldump() {
		if esArchivo(candidato) {
			return candidato, nil
		}
	}

	return "", fmt.Errorf("no se encontró mysqldump. Instale MySQL/MariaDB o defina la variable FINCA_MYSQLDUMP con la ruta al ejecutable")
}

func candidatosMysqldump() []string {
	var candidatos []string

	if runtime.GOOS == "windows" {
		if volumen := filepath.VolumeName(RutaBackupPorDefecto()); volumen != "" {
			raiz := volumen + string(os.PathSeparator)
			candidatos = append(candidatos,
				filepath.Join(raiz, "xampp", "mysql", "bin", "mysqldump.exe"),
				filepath.Join(raiz, "wamp64", "bin", "mysql", "mysql", "bin", "mysqldump.exe"),
			)
		}

		candidatos = append(candidatos,
			`C:\xampp\mysql\bin\mysqldump.exe`,
			`D:\xampp\mysql\bin\mysqldump.exe`,
		)

		for _, variable := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
			raiz := os.Getenv(variable)
			if raiz == "" {
				continue
			}
			candidatos = append(candidatos,
				filepath.Join(raiz, "MySQL", "MySQL Server 8.0", "bin", "mysqldump.exe"),
				filepath.Join(raiz, "MySQL", "MySQL Server 5.7", "bin", "mysqldump.exe"),
			)
			patrones, _ := filepath.Glob(filepath.Join(raiz, "MySQL", "MySQL Server *", "bin", "mysqldump.exe"))
			candidatos = append(candidatos, patrones...)
		}
	}

	return candidatos
}

func esArchivo(ruta string) bool {
	info, err := os.Stat(ruta)
	return err == nil && !info.IsDir()
}
