// Comi como programa suelto: al abrir comi.exe sale en el navegador una página que pregunta
// de quién es la mascota y la enseña. Mira el gráfico público, así que no pide ninguna clave.

package main

import (
	"cmp"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Al compilar a Comi, su config.json, sus dibujos y su página se quedan dentro del
// programa. Así funciona en cualquier carpeta, haya lo que haya en ella.
//
//go:embed config.json dibujos/*.txt pagina.html
var incluidos embed.FS

var plantilla = template.Must(template.ParseFS(incluidos, "pagina.html"))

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

// Pagina es lo que rellena los huecos de pagina.html.
type Pagina struct {
	Nombre  string // el de la mascota
	Icono   template.URL
	Usuario string
	Tarjeta template.URL
	Dice    string
	Error   string // lo que ha pasado si no hay tarjeta
	Detalle string // y su parte técnica
}

// incrustar convierte una imagen en una dirección que la lleva dentro.
func incrustar(tipo string, imagen []byte) template.URL {
	return template.URL("data:" + tipo + ";base64," + base64.StdEncoding.EncodeToString(imagen))
}

// atender prepara la página cada vez que el navegador la pide: con la mascota de un usuario
// o, si todavía no hay ninguno, solo con el cuadro para escribirlo.
func atender(w http.ResponseWriter, r *http.Request) {
	config, err := leerConfig()
	pagina := Pagina{
		Nombre:  config.Nombre,
		Icono:   incrustar("image/png", dibujarIcono(64)),
		Usuario: strings.TrimPrefix(strings.TrimSpace(r.FormValue("usuario")), "@"),
	}
	if err == nil && pagina.Usuario != "" {
		var svg string
		if svg, pagina.Dice, err = retratar(pagina.Usuario, ""); err == nil {
			pagina.Tarjeta = incrustar("image/svg+xml", []byte(svg))
		}
	}
	if err != nil {
		pagina.Error = err.Error()
		if causa := errors.Unwrap(err); causa != nil {
			pagina.Detalle = causa.Error()
			pagina.Error = strings.TrimSuffix(pagina.Error, ": "+pagina.Detalle)
		}
	}
	plantilla.Execute(w, pagina)
}

// abrirPagina es lo que pasa al abrir el programa con doble clic: enseña en el navegador
// una página donde escribir un usuario y ver su mascota.
func abrirPagina() error {
	// 127.0.0.1 es este mismo ordenador, así que nadie más de la red puede entrar en la
	// página. El 0 deja que el sistema elija una puerta que esté libre.
	puerta, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	direccion := "http://" + puerta.Addr().String()
	fmt.Println("\nLa página de la mascota se ha abierto en tu navegador.")
	fmt.Println("Si no la ves, entra en " + direccion)
	fmt.Println("\nCuando termines, cierra esta ventana.")
	navegador := map[string]string{"windows": "explorer", "darwin": "open"}[runtime.GOOS]
	exec.Command(cmp.Or(navegador, "xdg-open"), direccion).Start() // si falla, queda escrita la dirección
	rutas := http.NewServeMux()
	rutas.HandleFunc("GET /{$}", atender)
	return http.Serve(puerta, rutas)
}
