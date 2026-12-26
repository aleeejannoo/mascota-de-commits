// Una mascota que come commits.
//
// Lee las contribuciones de un usuario de GitHub, decide cómo se encuentra la
// mascota y la dibuja en mascota.svg. No hay que instalar nada aparte de Go.
package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
)

// Días sin comer a partir de los que cambia de ánimo.
const (
	hambrientaDesde = 2
	tristeDesde     = 4
	dormidaDesde    = 10
)

const consulta = `
query($usuario: String!) {
  user(login: $usuario) {
    contributionsCollection {
      contributionCalendar {
        weeks { contributionDays { date contributionCount contributionLevel } }
      }
    }
  }
}
`

var niveles = []string{"NONE", "FIRST_QUARTILE", "SECOND_QUARTILE", "THIRD_QUARTILE", "FOURTH_QUARTILE"}

// Config es lo que se puede ajustar en config.json.
type Config struct {
	Nombre      string `json:"nombre"`
	JovenDesde  int    `json:"joven_desde"`
	AdultaDesde int    `json:"adulta_desde"`
}

type Dia struct {
	Fecha   time.Time
	Bocados int // contribuciones de ese día
	Nivel   int // intensidad del verde en GitHub, de 0 a 4
}

type Estado struct {
	Etapa        string
	Animo        string
	BocadosHoy   int
	DiasSinComer int
	UltimaComida time.Time // el último día que comió
	Racha        int
	Total        int
	Meta         int // bocados que pide la siguiente etapa; 0 si ya no crece más
}

// Respuesta es lo que contesta GitHub, con la misma forma que la consulta.
type Respuesta struct {
	Errors []struct{ Message string }
	Data   struct {
		User struct {
			ContributionsCollection struct {
				ContributionCalendar struct {
					Weeks []struct {
						ContributionDays []struct {
							Date              string
							ContributionCount int
							ContributionLevel string
						}
					}
				}
			}
		}
	}
}

// pedirDias pide a GitHub el último año de contribuciones, del día más antiguo a hoy.
func pedirDias(usuario, token string) ([]Dia, error) {
	cuerpo, err := json.Marshal(map[string]any{
		"query":     consulta,
		"variables": map[string]string{"usuario": usuario},
	})
	if err != nil {
		return nil, err
	}
	api := cmp.Or(os.Getenv("GITHUB_GRAPHQL_URL"), "https://api.github.com/graphql")
	peticion, err := http.NewRequest(http.MethodPost, api, bytes.NewReader(cuerpo))
	if err != nil {
		return nil, err
	}
	peticion.Header.Set("Authorization", "Bearer "+token)
	peticion.Header.Set("User-Agent", "mascota-de-commits")

	cliente := http.Client{Timeout: 30 * time.Second}
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		return nil, fmt.Errorf("no he podido conectar con GitHub: %w", err)
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub ha rechazado la petición (%s)", respuesta.Status)
	}
	var datos Respuesta
	if err := json.NewDecoder(respuesta.Body).Decode(&datos); err != nil {
		return nil, fmt.Errorf("no entiendo la respuesta de GitHub: %w", err)
	}
	if len(datos.Errors) > 0 {
		return nil, fmt.Errorf("GitHub ha respondido con un error: %s", datos.Errors[0].Message)
	}

	var dias []Dia
	for _, semana := range datos.Data.User.ContributionsCollection.ContributionCalendar.Weeks {
		for _, d := range semana.ContributionDays {
			fecha, err := time.Parse(time.DateOnly, d.Date)
			if err != nil {
				return nil, err
			}
			nivel := slices.Index(niveles, d.ContributionLevel)
			if nivel < 0 {
				return nil, fmt.Errorf("GitHub usa un nivel de contribuciones que no conozco: %q", d.ContributionLevel)
			}
			dias = append(dias, Dia{fecha, d.ContributionCount, nivel})
		}
	}
	if len(dias) == 0 {
		return nil, errors.New("GitHub ha respondido sin ningún día de contribuciones")
	}
	return dias, nil
}

// calcularEstado resume el último año en lo que hace falta para dibujar la mascota.
func calcularEstado(dias []Dia, config Config) Estado {
	total := 0
	for _, dia := range dias {
		total += dia.Bocados
	}
	hoy := len(dias) - 1
	sinComer := 0
	for i := hoy; i >= 0 && dias[i].Bocados == 0; i-- {
		sinComer++
	}
	// El día de hoy aún no ha terminado: si está vacío, todavía no rompe la racha.
	ultimo := hoy
	if dias[hoy].Bocados == 0 {
		ultimo--
	}
	racha := 0
	for i := ultimo; i >= 0 && dias[i].Bocados > 0; i-- {
		racha++
	}

	etapa, meta := "adulta", 0
	switch {
	case total == 0:
		etapa, meta = "huevo", 1
	case total < config.JovenDesde:
		etapa, meta = "bebé", config.JovenDesde
	case total < config.AdultaDesde:
		etapa, meta = "joven", config.AdultaDesde
	}

	animo := "contenta"
	switch {
	case total == 0:
		animo = "esperando"
	case sinComer >= dormidaDesde:
		animo = "dormida"
	case sinComer >= tristeDesde:
		animo = "triste"
	case sinComer >= hambrientaDesde:
		animo = "hambrienta"
	}

	return Estado{
		Etapa:        etapa,
		Animo:        animo,
		BocadosHoy:   dias[hoy].Bocados,
		DiasSinComer: sinComer,
		UltimaComida: dias[hoy].Fecha.AddDate(0, 0, -sinComer),
		Racha:        racha,
		Total:        total,
		Meta:         meta,
	}
}

var semana = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}

// frase es lo que dice la mascota. Cada \n es un salto de línea en el bocadillo.
// Dice el día de la semana en vez de «hoy» o «ayer» porque la tarjeta puede tardar
// horas en actualizarse, y mientras tanto dejaría de ser verdad.
func frase(e Estado) string {
	switch e.Animo {
	case "esperando":
		return "Toc, toc.\nSácame de aquí\ncon un commit."
	case "hambrienta":
		return fmt.Sprintf("Llevo %d días\nsin comer.\n¿Me das un commit?", e.DiasSinComer)
	case "triste":
		return fmt.Sprintf("Llevo %d días\nsin comer. ¿Te has\nolvidado de mí?", e.DiasSinComer)
	case "dormida":
		return fmt.Sprintf("Zzz... %d días\nsin comer. Con un\ncommit despierto.", e.DiasSinComer)
	}
	dia := semana[e.UltimaComida.Weekday()]
	switch {
	case e.BocadosHoy > 0 && e.Racha >= 7:
		return fmt.Sprintf("¡%d días seguidos!\nQué buena vida.", e.Racha)
	case e.BocadosHoy > 0:
		return fmt.Sprintf("¡Ñam! El %s\ncomí %s.", dia, contar(e.BocadosHoy, "bocado", "bocados"))
	case e.Racha >= 3:
		return fmt.Sprintf("Racha de %d días.\n¿La seguimos?", e.Racha)
	}
	return fmt.Sprintf("El %s cené\nbien. ¿Repetimos?", dia)
}

func leerConfig() (Config, error) {
	datos, err := incluidos.ReadFile("config.json")
	if err != nil {
		return Config{}, err
	}
	return interpretarConfig(datos)
}

// interpretarConfig entiende el contenido de config.json y avisa si algo no cuadra.
// Un dato que falta o que tiene el nombre mal escrito llega aquí vacío o a cero.
func interpretarConfig(datos []byte) (Config, error) {
	var config Config
	if err := json.Unmarshal(datos, &config); err != nil {
		return config, fmt.Errorf("config.json está mal escrito: %w", err)
	}
	config.Nombre = sinInvisibles(config.Nombre)
	if config.Nombre == "" {
		return config, errors.New("config.json no vale: falta el nombre")
	}
	if config.JovenDesde < 1 || config.AdultaDesde <= config.JovenDesde {
		return config, errors.New("config.json no vale: tienen que estar joven_desde (1 o más) y adulta_desde (mayor que joven_desde)")
	}
	return config, nil
}

// sinInvisibles quita los caracteres de control, que no se ven y romperían el SVG.
func sinInvisibles(texto string) string {
	return strings.TrimSpace(strings.Map(func(letra rune) rune {
		if unicode.IsControl(letra) || letra == '\uFFFE' || letra == '\uFFFF' {
			return -1
		}
		return letra
	}, texto))
}

// retratar dibuja la mascota de un usuario y cuenta en una línea cómo está. Sin token, mira
// su gráfico público.
func retratar(usuario, token string) (svg, dice string, err error) {
	config, err := leerConfig()
	if err != nil {
		return "", "", err
	}
	var dias []Dia
	if token == "" {
		dias, err = pedirGrafico(usuario)
	} else {
		dias, err = pedirDias(usuario, token)
	}
	if err != nil {
		return "", "", err
	}
	estado := calcularEstado(dias, config)
	bocadillo := frase(estado)
	dice = fmt.Sprintf("%s (%s): %s", config.Nombre, estado.Etapa, strings.ReplaceAll(bocadillo, "\n", " "))
	return dibujar(estado, dias, config.Nombre, bocadillo), dice, nil
}

// guardarMascota guarda en mascota.svg el dibujo de la mascota de un usuario.
func guardarMascota(usuario, token string) error {
	svg, dice, err := retratar(usuario, token)
	if err != nil {
		return err
	}
	fmt.Println(dice)
	return os.WriteFile("mascota.svg", []byte(svg), 0o644)
}

func main() {
	log.SetFlags(0) // los errores salen sin la fecha delante
	usuario := flag.String("usuario", os.Getenv("GITHUB_REPOSITORY_OWNER"), "tu usuario de GitHub")
	galeria := flag.Bool("galeria", false, "dibuja todos sus estados en galeria/, con datos inventados")
	icono := flag.Bool("icono", false, "guarda el icono donde go build lo encuentra al compilar comi.exe")
	flag.Parse()

	var err error
	switch {
	case *galeria:
		err = dibujarGaleria()
	case *icono:
		err = guardarIcono()
	case *usuario == "":
		err = abrirPagina()
	default:
		err = guardarMascota(*usuario, os.Getenv("GITHUB_TOKEN"))
	}
	if err != nil {
		log.Fatal(err)
	}
}
