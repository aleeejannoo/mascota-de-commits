// Todo lo que rodea a la mascota: el cielo, que cambia con su ánimo, y el prado.

package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

var (
	estrellas = [][2]int{{206, 16}, {268, 22}, {300, 48}, {352, 12}, {456, 34}, {446, 168}}
	gotas     = [][2]int{{260, 38}, {280, 50}, {300, 36}, {446, 48}, {462, 60}}
)

// pintarPaisaje pinta el cielo que toca según el ánimo, las lomas del fondo y la tierra.
func pintarPaisaje(animo string) string {
	var svg strings.Builder
	poner := func(clase, dibujo string, columna, fila int) {
		fmt.Fprintf(&svg, `<path class="%s" d="%s"/>`, clase, trazo(leer(dibujo), columna, fila, dibujo[0]))
	}

	fmt.Fprintf(&svg, `<g shape-rendering="crispEdges"><rect class="cielo %s" width="%d" height="%d"/>`, animo, ancho, suelo)
	switch animo {
	case "dormida":
		poner("luna", "luna", 40, -23)
		for _, e := range estrellas {
			fmt.Fprintf(&svg, `<rect class="luna" x="%d" y="%d" width="4" height="4"/>`, e[0], e[1])
		}
	case "hambrienta", "triste":
		poner("nubarron", "nube", 25, -23)
		poner("nubarron", "nube", 46, -22)
	default:
		poner("sol", "sol", 46, -24)
		poner("nube", "nube", 25, -23)
		poner("nube", "nube", 46, -15)
	}
	if animo == "triste" {
		svg.WriteString(`<g class="lluvia">`)
		for _, g := range gotas {
			fmt.Fprintf(&svg, `<rect x="%d" y="%d" width="3" height="9"/>`, g[0], g[1])
		}
		svg.WriteString(`</g>`)
	}

	fmt.Fprintf(&svg, `<path class="loma %s" d="`, animo)
	for columna := -3; columna < semanas+3; columna++ { // una onda redondeada a cuadraditos
		c := float64(columna)
		filas := int(math.Round(1.6 + 1.5*math.Sin(c/4.6+1.1) + 0.8*math.Sin(c/2.3)))
		if filas > 0 {
			x, y := esquina(columna, -filas)
			fmt.Fprintf(&svg, "M%d %dh%dv%dh-%dz", x, y, paso, filas*paso, paso)
		}
	}
	fmt.Fprintf(&svg, `"/><rect class="tierra" y="%d" width="%d" height="%d"/></g>`, suelo-1, ancho, pie-suelo+1)
	return svg.String()
}

// pintarPrado planta las últimas semanas de contribuciones: cada día es un cuadradito
// más verde cuanto más se hizo, y los mejores días dan flor. Como en GitHub, cada
// semana empieza en domingo.
func pintarPrado(dias []Dia) string {
	domingo := func(fecha time.Time) time.Time { return fecha.AddDate(0, 0, -int(fecha.Weekday())) }
	ultimo := domingo(dias[len(dias)-1].Fecha)
	var porNivel [5]strings.Builder
	var petalos, centros strings.Builder
	for _, dia := range dias {
		columna := semanas - 1 - int(ultimo.Sub(domingo(dia.Fecha)).Hours())/(7*24)
		if columna < 0 {
			continue
		}
		fila := int(dia.Fecha.Weekday())
		porNivel[dia.Nivel].WriteString(cuadradito(columna, fila))
		if dia.Nivel == 4 {
			x, y := margen+columna*paso, prado+fila*paso
			fmt.Fprintf(&petalos, "M%d %dh3v3h3v3h-3v3h-3v-3h-3v-3h3z", x+2, y-1)
			fmt.Fprintf(&centros, "M%d %dh3v3h-3z", x+2, y+2)
		}
	}
	var svg strings.Builder
	for nivel := range porNivel {
		fmt.Fprintf(&svg, `<g class="n%d">%s</g>`, nivel, porNivel[nivel].String())
	}
	fmt.Fprintf(&svg, `<path class="petalos" d="%s"/><path class="centros" d="%s"/>`, petalos.String(), centros.String())
	return svg.String()
}

// cuadradito es el cuadradito de un día en el prado.
func cuadradito(columna, fila int) string {
	return fmt.Sprintf(`<rect x="%d" y="%d" width="7" height="7" rx="1.5"/>`, margen+columna*paso, prado+fila*paso)
}
