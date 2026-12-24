// Dibuja la mascota en todos sus estados con datos inventados, sin conexión.
// Sirve para ver los cambios que hagas en los dibujos, los colores o el paisaje.

package main

import (
	"fmt"
	"html"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"time"
)

// Unas fechas fijas, para que la galería no cambie cada día.
var (
	hoyDeMentira = time.Date(2026, time.October, 14, 0, 0, 0, 0, time.UTC)
	navidad      = time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)
)

// Bocados en el último año, días sin comer y días seguidos que comió justo antes.
var ejemplos = []struct {
	archivo                string
	hoy                    time.Time
	total, sinComer, racha int
}{
	{"huevo", hoyDeMentira, 0, 0, 0},
	{"bebe", hoyDeMentira, 28, 0, 4},
	{"joven", hoyDeMentira, 140, 1, 5},
	{"adulta", hoyDeMentira, 620, 0, 12},
	{"hambrienta", hoyDeMentira, 36, 3, 2},
	{"triste", hoyDeMentira, 110, 6, 1},
	{"dormida", hoyDeMentira, 300, 23, 4},
	{"navidad", navidad, 140, 0, 3},
}

// inventarDias reparte los bocados por el año, con más actividad cuanto más reciente.
func inventarDias(hoy time.Time, total, sinComer, racha int) []Dia {
	azar := rand.New(rand.NewPCG(4, 0)) // con la misma semilla sale siempre el mismo reparto
	cuentas := make([]int, 365)         // cuentas[0] es hoy
	for i := range racha {
		cuentas[sinComer+i] = 1
	}
	alcance := min(len(cuentas)-sinComer, total)
	for quedan := total - racha; quedan > 0; {
		i := sinComer + int(float64(alcance)*(1-math.Sqrt(1-azar.Float64())))
		if i != sinComer+racha { // el hueco que marca dónde empezó la racha
			cuentas[i]++
			quedan--
		}
	}

	maximo := max(slices.Max(cuentas), 1)
	var dias []Dia
	for i, bocados := range slices.Backward(cuentas) {
		nivel := math.Ceil(4 * float64(bocados) / float64(maximo))
		dias = append(dias, Dia{hoy.AddDate(0, 0, -i), bocados, int(nivel)})
	}
	return dias
}

// panel es cada una de las mascotas de una tira, con su rótulo.
type panel struct{ etapa, animo, titulo, detalle string }

// pintarTira pone varias mascotas en fila en una sola imagen, para el README.
func pintarTira(paneles []panel) string {
	const lado, altura = 21 * paso, suelo + 12 // el trozo de paisaje que rodea a la mascota
	const solape = 2                           // cada trozo pisa un poco al anterior, para que no se note la junta
	var svg strings.Builder
	var rotulos []string
	izquierda, _ := esquina(centro-10, 0)
	for i, p := range paneles {
		fmt.Fprintf(&svg, `<svg x="%d" width="%d" height="%d" viewBox="%d 0 %d %d">`,
			i*lado-solape, lado+solape, altura, izquierda-solape, lado+solape, altura)
		svg.WriteString(pintarPaisaje(p.animo))
		svg.WriteString(pintarMascota(Estado{Etapa: p.etapa, Animo: p.animo}, hoyDeMentira))
		svg.WriteString("</svg>\n")
		medio := i*lado + lado/2
		fmt.Fprintf(&svg, `<text class="titulo" x="%d" y="%d">%s</text>`, medio, altura+37, html.EscapeString(p.titulo))
		fmt.Fprintf(&svg, `<text class="detalle" x="%d" y="%d">%s</text>`+"\n", medio, altura+70, html.EscapeString(p.detalle))
		rotulos = append(rotulos, p.titulo+", "+p.detalle)
	}
	return enmarcar(len(paneles)*lado, altura+86, strings.Join(rotulos, "; "), svg.String())
}

func dibujarGaleria() error {
	config, err := leerConfig()
	if err != nil {
		return err
	}
	if err := os.MkdirAll("galeria", 0o755); err != nil {
		return err
	}
	pagina := []string{
		`<!doctype html>`,
		`<meta charset="utf-8">`,
		`<title>Galería</title>`,
		`<meta name="color-scheme" content="light dark">`,
	}
	guardar := func(archivo, descripcion, svg string) error {
		pagina = append(pagina, fmt.Sprintf(`<img src="%s.svg" alt="%s">`, archivo, descripcion))
		return os.WriteFile("galeria/"+archivo+".svg", []byte(svg), 0o644)
	}

	trasDias := func(dias int) string { return "a los " + contar(dias, "día", "días") }
	if err := guardar("etapas", "las etapas", pintarTira([]panel{
		{"huevo", "esperando", "Huevo", "al empezar"},
		{"bebé", "contenta", "Bebé", contar(1, "bocado", "bocados")},
		{"joven", "contenta", "Joven", contar(config.JovenDesde, "bocado", "bocados")},
		{"adulta", "contenta", "Adulta", contar(config.AdultaDesde, "bocado", "bocados")},
	})); err != nil {
		return err
	}
	if err := guardar("animos", "los ánimos", pintarTira([]panel{
		{"bebé", "contenta", "Contenta", "come a diario"},
		{"bebé", "hambrienta", "Hambrienta", trasDias(hambrientaDesde)},
		{"bebé", "triste", "Triste", trasDias(tristeDesde)},
		{"bebé", "dormida", "Dormida", trasDias(dormidaDesde)},
	})); err != nil {
		return err
	}
	for _, e := range ejemplos {
		dias := inventarDias(e.hoy, e.total, e.sinComer, e.racha)
		estado := calcularEstado(dias, config)
		svg := dibujar(estado, dias, config.Nombre, frase(estado))
		if err := guardar(e.archivo, estado.Etapa+", "+estado.Animo, svg); err != nil {
			return err
		}
	}
	if err := os.WriteFile("galeria/index.html", []byte(strings.Join(pagina, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Printf("%d dibujos en galeria/index.html\n", len(ejemplos)+2)
	return nil
}
