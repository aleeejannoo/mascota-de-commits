// Dibuja la mascota en todos sus estados con datos inventados, sin conexión.
// Sirve para ver los cambios que hagas en dibujos/ o en dibujar.go.

package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"time"
)

// Una fecha fija, para que la galería no cambie cada día.
var hoyDeMentira = time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC)

// Bocados en el último año, días sin comer y días seguidos que comió justo antes.
var ejemplos = []struct {
	archivo                string
	total, sinComer, racha int
}{
	{"huevo", 0, 0, 0},
	{"bebe", 28, 0, 4},
	{"joven", 140, 1, 5},
	{"adulta", 620, 0, 12},
	{"hambrienta", 36, 3, 2},
	{"triste", 110, 6, 1},
	{"dormida", 300, 23, 4},
}

// inventarDias reparte los bocados por el año, con más actividad cuanto más reciente.
func inventarDias(total, sinComer, racha int) []Dia {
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
		dias = append(dias, Dia{hoyDeMentira.AddDate(0, 0, -i), bocados, int(nivel)})
	}
	return dias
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
	for _, e := range ejemplos {
		dias := inventarDias(e.total, e.sinComer, e.racha)
		estado := calcularEstado(dias, config)
		svg := dibujar(estado, dias, config.Nombre, frase(estado))
		if err := os.WriteFile("galeria/"+e.archivo+".svg", []byte(svg), 0o644); err != nil {
			return err
		}
		pagina = append(pagina, fmt.Sprintf(`<img src="%s.svg" alt="%s, %s">`, e.archivo, estado.Etapa, estado.Animo))
	}
	if err := os.WriteFile("galeria/index.html", []byte(strings.Join(pagina, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Printf("%d dibujos en galeria/index.html\n", len(ejemplos))
	return nil
}
