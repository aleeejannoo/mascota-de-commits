// Comi como programa suelto: al abrir comi.exe pregunta de quién es la mascota, la
// dibuja y la enseña. Mira el gráfico público del perfil, así que no pide ninguna clave.

package main

import (
	"bufio"
	"cmp"
	"embed"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Al compilar a Comi, su config.json y sus dibujos se quedan dentro del programa. Así
// funciona en cualquier carpeta, haya lo que haya en ella.
//
//go:embed config.json dibujos/*.txt
var incluidos embed.FS

var (
	casillas = regexp.MustCompile(`<td [^>]*data-date="([^"]+)" id="([^"]+)" data-level="(\d+)"`)
	avisos   = regexp.MustCompile(`<tool-tip [^>]*for="([^"]+)"[^>]*>\s*(No|[\d,]+) contribution`)
)

var errGrafico = errors.New("no entiendo el gráfico de GitHub; si ha cambiado, hará falta una versión nueva de Comi")

// pedirGrafico lee el último año del gráfico público de un perfil, sin iniciar sesión.
func pedirGrafico(usuario string) ([]Dia, error) {
	github := cmp.Or(os.Getenv("GITHUB_SERVER_URL"), "https://github.com")
	cliente := http.Client{Timeout: 30 * time.Second}
	respuesta, err := cliente.Get(github + "/users/" + url.PathEscape(usuario) + "/contributions")
	if err != nil {
		return nil, fmt.Errorf("no he podido conectar con GitHub: %w", err)
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("no encuentro a %s en GitHub", usuario)
	}
	if respuesta.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub ha rechazado la petición (%s)", respuesta.Status)
	}
	pagina, err := io.ReadAll(respuesta.Body)
	if err != nil {
		return nil, fmt.Errorf("se ha cortado la conexión con GitHub: %w", err)
	}
	return interpretarGrafico(string(pagina))
}

// interpretarGrafico saca los días de la página del gráfico. Vienen por filas, primero
// todos los domingos, y los bocados de cada casilla están en un aviso aparte.
func interpretarGrafico(pagina string) ([]Dia, error) {
	bocados := map[string]int{}
	for _, aviso := range avisos.FindAllStringSubmatch(pagina, -1) {
		bocados[aviso[1]], _ = strconv.Atoi(strings.ReplaceAll(aviso[2], ",", "")) // "No" son 0
	}
	var dias []Dia
	for _, casilla := range casillas.FindAllStringSubmatch(pagina, -1) {
		fecha, err := time.Parse(time.DateOnly, casilla[1])
		cuantos, hayAviso := bocados[casilla[2]]
		nivel, _ := strconv.Atoi(casilla[3])
		if err != nil || !hayAviso || nivel >= len(niveles) {
			return nil, errGrafico
		}
		dias = append(dias, Dia{fecha, cuantos, nivel})
	}
	if len(dias) == 0 {
		return nil, errGrafico
	}
	slices.SortFunc(dias, func(a, b Dia) int { return a.Fecha.Compare(b.Fecha) })
	return dias, nil
}

// conversar es lo que pasa al abrir el programa con doble clic: pide usuarios y enseña
// sus mascotas hasta que se pulsa Intro sin escribir nada.
func conversar() error {
	entrada := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nEscribe un usuario de GitHub para ver su mascota, o pulsa Intro para salir: ")
		if !entrada.Scan() {
			return errors.New("dime de quién es la mascota con --usuario")
		}
		usuario := strings.TrimPrefix(strings.TrimSpace(entrada.Text()), "@")
		if usuario == "" {
			return nil
		}
		svg, err := retratar(usuario, "")
		if err == nil {
			err = mostrar(svg)
		}
		if err != nil {
			fmt.Println("No ha salido bien:", err)
		}
	}
}

// mostrar abre un dibujo en el navegador. Lo mete en una página, que se guarda con los
// archivos temporales, porque Windows no siempre sabe con qué abrir un SVG.
func mostrar(svg string) error {
	pagina := `<!doctype html><meta charset="utf-8"><title>Tu mascota</title>` +
		`<meta name="color-scheme" content="light dark">` + "\n" + svg
	if err := os.WriteFile(filepath.Join(os.TempDir(), "mascota.html"), []byte(pagina), 0o644); err != nil {
		return err
	}
	programa := map[string]string{"windows": "explorer", "darwin": "open"}[runtime.GOOS]
	orden := exec.Command(cmp.Or(programa, "xdg-open"), "mascota.html")
	orden.Dir = os.TempDir()
	return orden.Start()
}
