// Convierte el estado de la mascota en un SVG hecho de cuadraditos.

package main

import (
	"fmt"
	"html"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Todo se coloca en una cuadrícula como la del gráfico de GitHub. La fila 0 es
// la primera del prado y la mascota ocupa las filas negativas, justo encima.
const (
	lado    = 7 // tamaño de cada cuadradito, en píxeles
	paso    = 9 // distancia entre un cuadradito y el siguiente
	margen  = 24
	semanas = 48               // columnas del prado
	centro  = 35               // columna sobre la que se planta la mascota
	suelo   = margen + 21*paso // 20 filas para la mascota y una más para que salte
	ancho   = 2*margen + semanas*paso - (paso - lado)
	alto    = suelo + 7*paso - (paso - lado) + margen
)

// Archivo de cada etapa y dónde lleva la cara (columna y fila dentro del dibujo).
var etapas = map[string]struct {
	archivo string
	cara    []int
}{
	"huevo":  {"huevo", nil},
	"bebé":   {"bebe", []int{2, 6}},
	"joven":  {"joven", []int{3, 7}},
	"adulta": {"adulta", []int{5, 10}},
}

// pintura es el color que pinta cada letra de los archivos de dibujos/.
type pintura struct {
	letra rune
	color string
}

var (
	coloresCuerpo = []pintura{
		{'#', "#1a7f37"}, // contorno
		{'o', "#6fdd8b"}, // piel
		{'+', "#4ac26b"}, // sombra
		{'-', "#aceebb"}, // barriga y brillos
		{'h', "#2da44e"}, // hojas
		{'p', "#ff80c8"}, // pétalos
		{'a', "#eac54f"}, // centro de la flor
		{'b', "#ffffff"}, // cáscara del huevo
	}
	coloresCara = []pintura{
		{'n', "#1f2328"}, // ojos y boca
		{'b', "#1f2328"}, // el trozo del ojo que lleva el brillo
		{'r', "#ff80c8"}, // mofletes y lengua
	}
	colorBrillo = []pintura{{'b', "#ffffff"}}
	colorGota   = []pintura{{'g', "#54aeff"}}
	colorZeta   = []pintura{{'z', "#818b98"}}
)

// Cuánto color pierde según el ánimo: 0 es todo su color y 1, gris.
var palidez = map[string]float64{"esperando": 0, "contenta": 0, "hambrienta": 0.35, "triste": 0.65, "dormida": 1}

const estilo = `
:root { --fondo: #ffffff; --borde: #d1d9e0; --texto: #1f2328; --suave: #59636e;
  --n0: #eff2f5; --n1: #aceebb; --n2: #4ac26b; --n3: #2da44e; --n4: #116329 }
@media (prefers-color-scheme: dark) {
  :root { --fondo: #0d1117; --borde: #3d444d; --texto: #f0f6fc; --suave: #9198a1;
    --n0: #151b23; --n1: #033a16; --n2: #196c2e; --n3: #2ea043; --n4: #56d364 }
}
.n0 { fill: var(--n0) } .n1 { fill: var(--n1) } .n2 { fill: var(--n2) }
.n3 { fill: var(--n3) } .n4 { fill: var(--n4) }
.tarjeta { fill: var(--fondo); stroke: var(--borde) }
text { fill: var(--texto); font: 15px -apple-system, BlinkMacSystemFont, "Segoe UI",
  "Noto Sans", Helvetica, Arial, sans-serif }
.nombre { font-size: 22px; font-weight: 600 }
.detalle { font-size: 13px; fill: var(--suave) }
.mascota { stroke-width: 2 }
.comida { fill: #116329; stroke: #ffffff; stroke-width: 1.5 }
.comida, .bocado { opacity: 0 }
@media (prefers-reduced-motion: no-preference) {
  .ojos { animation: parpadear 7s step-end infinite }
  .contenta { animation: saltar 7s step-end infinite }
  .comida { animation: volar 7s step-end infinite }
  .bocado { animation: masticar 7s step-end infinite }
  .gota { animation: caer 2.4s step-end infinite }
  .zeta { animation: 4s step-end infinite }
  .esperando { animation: tambalear 4s ease-in-out infinite }
}
@keyframes parpadear { 0% { opacity: 1 } 20% { opacity: 0 } 22% { opacity: 1 } }
@keyframes saltar { 0%, 87%, 93% { transform: none } 84%, 90% { transform: translateY(-9px) } }
@keyframes volar {
  0% { opacity: 0 }
  40% { opacity: 1; transform: none; animation-timing-function: steps(8) }
  52% { opacity: 1; transform: translate(0, var(--sube)); animation-timing-function: steps(8) }
  64% { opacity: 1; transform: translate(var(--cruza), var(--sube)) }
  66%, 100% { opacity: 0; transform: translate(var(--cruza), var(--sube)) }
}
@keyframes masticar {
  0%, 67%, 73%, 79% { opacity: 0 }
  60%, 70%, 76% { opacity: 1 }
}
@keyframes caer {
  0% { transform: none } 40% { transform: translateY(9px) }
  55% { transform: translateY(18px) } 70%, 100% { opacity: 0; transform: translateY(18px) }
}
@keyframes zeta1 { 0% { opacity: 0 } 15% { opacity: 1 } }
@keyframes zeta2 { 0% { opacity: 0 } 35% { opacity: 1 } }
@keyframes zeta3 { 0% { opacity: 0 } 55% { opacity: 1 } }
@keyframes tambalear {
  0%, 60%, 84%, 100% { transform: none } 64%, 76% { transform: rotate(-5deg) }
  70%, 80% { transform: rotate(5deg) }
}
`

// leer lee un dibujo: una lista de filas de texto.
func leer(nombre string) []string {
	datos, err := incluidos.ReadFile("dibujos/" + nombre + ".txt")
	if err != nil {
		log.Fatal(err)
	}
	filas := strings.Fields(string(datos))
	if len(filas) == 0 {
		log.Fatalf("dibujos/%s.txt está vacío", nombre)
	}
	return filas
}

// palidecer acerca un color a su gris equivalente.
func palidecer(color string, cuanto float64) string {
	var r, g, b int
	fmt.Sscanf(color, "#%2x%2x%2x", &r, &g, &b)
	gris := 0.3*float64(r) + 0.59*float64(g) + 0.11*float64(b)
	acercar := func(canal int) int {
		c := float64(canal)
		return int(math.Round(c + (gris-c)*cuanto))
	}
	return fmt.Sprintf("#%02x%02x%02x", acercar(r), acercar(g), acercar(b))
}

func cuadradito(columna, fila, tamano int) string {
	centrar := (lado - tamano) / 2
	x, y := margen+columna*paso+centrar, suelo+fila*paso+centrar
	return fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" rx="1.5"/>`, x, y, tamano, tamano)
}

// pintar pinta un dibujo con su esquina superior izquierda en (columna, fila).
func pintar(filas []string, columna, fila int, colores []pintura, tamano int) string {
	var grupos strings.Builder
	for _, p := range colores {
		var cuadraditos strings.Builder
		for f, letras := range filas {
			for c, letra := range letras {
				if letra == p.letra {
					cuadraditos.WriteString(cuadradito(columna+c, fila+f, tamano))
				}
			}
		}
		if cuadraditos.Len() > 0 {
			fmt.Fprintf(&grupos, `<g fill="%s" stroke="%s">%s</g>`, p.color, p.color, cuadraditos.String())
		}
	}
	return grupos.String()
}

// pintarPrado pinta las últimas semanas de contribuciones, que hacen de suelo.
// Como en GitHub, cada semana empieza en domingo.
func pintarPrado(dias []Dia) string {
	domingo := func(fecha time.Time) time.Time { return fecha.AddDate(0, 0, -int(fecha.Weekday())) }
	ultimo := domingo(dias[len(dias)-1].Fecha)
	var porNivel [5]strings.Builder
	for _, dia := range dias {
		columna := semanas - 1 - int(ultimo.Sub(domingo(dia.Fecha)).Hours())/(7*24)
		if columna >= 0 {
			porNivel[dia.Nivel].WriteString(cuadradito(columna, int(dia.Fecha.Weekday()), lado))
		}
	}
	prado := ""
	for nivel := range porNivel {
		prado += fmt.Sprintf(`<g class="n%d">%s</g>`, nivel, porNivel[nivel].String())
	}
	return prado
}

func pintarMascota(e Estado, hoy time.Time) string {
	etapa := etapas[e.Etapa]
	cuerpo := leer(etapa.archivo)
	columna, fila := centro-len(cuerpo[0])/2, -len(cuerpo)
	var colores []pintura
	for _, p := range coloresCuerpo {
		colores = append(colores, pintura{p.letra, palidecer(p.color, palidez[e.Animo])})
	}

	var svg strings.Builder
	fmt.Fprintf(&svg, `<g class="mascota %s" style="transform-origin: %gpx %dpx">`, e.Animo, margen+centro*paso+lado/2.0, suelo)
	svg.WriteString(pintar(cuerpo, columna, fila, colores, lado))
	if etapa.cara == nil {
		return svg.String() + "</g>"
	}

	// La primera fila de la cara es la mitad de arriba de los ojos: al ocultarla, parpadea.
	cara := leer("cara-" + e.Animo)
	x, y := columna+etapa.cara[0], fila+etapa.cara[1]
	fmt.Fprintf(&svg, `<g class="ojos">%s%s</g>`, pintar(cara[:1], x, y, coloresCara, lado), pintar(cara[:1], x, y, colorBrillo, 3))
	svg.WriteString(pintar(cara[1:], x, y+1, coloresCara, lado))
	fmt.Fprintf(&svg, `<g class="gota">%s</g>`, pintar(cara, x, y, colorGota, lado))
	if e.BocadosHoy > 0 {
		fmt.Fprintf(&svg, `<g class="bocado">%s</g>`, pintar(leer("cara-comiendo"), x, y, coloresCara, lado))
	}
	svg.WriteString("</g>")

	if e.BocadosHoy > 0 { // el cuadradito de hoy sale del prado y vuela hasta la boca
		salida := int(hoy.Weekday())
		sube, cruza := (y+2-salida)*paso, (x+4-(semanas-1))*paso
		fmt.Fprintf(&svg, `<g class="comida" style="--sube: %dpx; --cruza: %dpx">%s</g>`, sube, cruza, cuadradito(semanas-1, salida, lado))
	}

	if e.Animo == "dormida" {
		zeta := pintar(leer("zeta"), 0, 0, colorZeta, lado)
		for i, escala := range []float64{0.45, 0.6, 0.75} {
			zx := margen + (columna+len(cuerpo[0])-1)*paso + i*10
			zy := suelo + (fila+5)*paso - i*26
			mover := fmt.Sprintf("translate(%d %d) scale(%g) translate(%d %d)", zx, zy, escala, -margen, -suelo)
			fmt.Fprintf(&svg, `<g class="zeta" style="animation-name: zeta%d"><g transform="%s">%s</g></g>`, i+1, mover, zeta)
		}
	}
	return svg.String()
}

func contar(cantidad int, singular, plural string) string {
	numero := strconv.Itoa(cantidad)
	for i := len(numero) - 3; i > 0; i -= 3 {
		numero = numero[:i] + "." + numero[i:]
	}
	if cantidad == 1 {
		return numero + " " + singular
	}
	return numero + " " + plural
}

// Una línea del bocadillo: 26 letras como mucho, sin cortar palabras.
var lineaBocadillo = regexp.MustCompile(`(.{1,26})(?:\s|$)`)

func pintarTextos(e Estado, nombre, frase string) string {
	lineas := lineaBocadillo.FindAllStringSubmatch(frase, -1)
	altura := 20*len(lineas) + 20
	pico := 60 + altura - 28
	encoger := "" // un nombre largo se hace más pequeño para no pisar a la mascota
	if letras := utf8.RuneCountInString(nombre); letras > 16 {
		encoger = fmt.Sprintf(` style="font-size: %.1fpx"`, 22*16/float64(letras))
	}
	var svg strings.Builder
	fmt.Fprintf(&svg, `<text class="nombre"%s x="%d" y="44">%s<tspan class="detalle" dx="8">%s</tspan></text>`, encoger, margen, html.EscapeString(nombre), e.Etapa)
	fmt.Fprintf(&svg, `<rect class="n0" x="%d" y="60" width="214" height="%d" rx="8"/>`, margen, altura)
	fmt.Fprintf(&svg, `<path class="n0" d="M237 %dl11 9l-11 9z"/>`, pico)
	for i, linea := range lineas {
		fmt.Fprintf(&svg, `<text x="%d" y="%d">%s</text>`, margen+14, 85+20*i, html.EscapeString(linea[1]))
	}

	resumen, meta := "Aún no ha probado bocado", "1 bocado para nacer"
	if e.Etapa != "huevo" {
		racha := "Sin racha"
		if e.Racha > 0 {
			racha = "Racha de " + contar(e.Racha, "día", "días")
		}
		resumen = racha + " · " + contar(e.Total, "bocado", "bocados")
		meta = "Ya es adulta"
		if e.Faltan > 0 {
			meta = contar(e.Faltan, "bocado", "bocados") + " para crecer"
		}
	}
	fmt.Fprintf(&svg, `<text class="detalle" x="%d" y="170">%s</text>`, margen, resumen)
	llenos := int(10 * e.Progreso) // hacia abajo: solo se llena al llegar
	for i := range 10 {
		nivel := 0
		if i < llenos {
			nivel = 3
		}
		fmt.Fprintf(&svg, `<g class="n%d">%s</g>`, nivel, cuadradito(i, -3, lado))
	}
	fmt.Fprintf(&svg, `<text class="detalle" x="%d" y="%d">%s</text>`, margen+10*paso+8, suelo-3*paso+lado, meta)
	return svg.String()
}

// dibujar devuelve la tarjeta completa, lista para guardar como .svg.
func dibujar(e Estado, dias []Dia, nombre, frase string) string {
	return strings.Join([]string{
		fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="titulo">`, ancho, alto, ancho, alto),
		fmt.Sprintf(`<title id="titulo">%s: %s</title>`, html.EscapeString(nombre), html.EscapeString(strings.ReplaceAll(frase, "\n", " "))),
		"<style>" + estilo + "</style>",
		fmt.Sprintf(`<rect class="tarjeta" x="0.5" y="0.5" width="%d" height="%d" rx="6"/>`, ancho-1, alto-1),
		pintarTextos(e, nombre, frase),
		pintarPrado(dias),
		pintarMascota(e, dias[len(dias)-1].Fecha),
		"</svg>",
		"",
	}, "\n")
}
