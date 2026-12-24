// Convierte el estado de la mascota en un SVG de estilo píxel.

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
	paso    = 9 // lado de cada casilla de la cuadrícula, en píxeles
	margen  = 24
	semanas = 48               // columnas del prado
	centro  = 35               // columna sobre la que se planta la mascota
	suelo   = margen + 21*paso // 20 filas para la mascota y una más para que salte
	prado   = suelo + 3
	pie     = prado + 7*paso + 1 // la franja de abajo, con lo que le falta para crecer
	ancho   = 2*margen + semanas*paso - 2
	alto    = pie + 50
)

// Archivo de cada etapa y dónde lleva la cara y el gorro (columna y fila dentro del dibujo).
var etapas = map[string]struct {
	archivo     string
	cara, gorro []int
}{
	"huevo":  {"huevo", nil, nil},
	"bebé":   {"bebe", []int{2, 6}, []int{1, -2}},
	"joven":  {"joven", []int{3, 7}, []int{3, 0}},
	"adulta": {"adulta", []int{5, 10}, []int{4, 1}},
}

// pintura es el color que pinta cada letra de los archivos de dibujos/.
type pintura struct {
	letra byte
	color string
}

var (
	coloresCuerpo = []pintura{
		{'#', "#1a7f37"}, // contorno
		{'o', "#6fdd8b"}, // piel
		{'+', "#4ac26b"}, // sombra
		{'-', "#aceebb"}, // barriga y brillos
		{'h', "#2da44e"}, // hojas
		{'b', "#ffffff"}, // cáscara del huevo
	}
	coloresFlor = []pintura{
		{'p', "#ff80c8"}, // pétalos
		{'a', "#eac54f"}, // centro
	}
	coloresCara = []pintura{
		{'n', "#1f2328"}, // ojos y boca
		{'b', "#1f2328"}, // el trozo del ojo que lleva el brillo
		{'r', "#ff80c8"}, // mofletes y lengua
	}
	coloresGorro = []pintura{
		{'r', "#d1242f"}, // tela
		{'w', "#ffffff"}, // borde y pompón
	}
	colorGota = []pintura{{'g', "#54aeff"}}
	colorZeta = []pintura{{'z', "#d1d9e0"}}
)

// Cuánto color pierde según el ánimo: 0 es todo su color y 1, gris.
var palidez = map[string]float64{"esperando": 0, "contenta": 0, "hambrienta": 0.35, "triste": 0.65, "dormida": 1}

const estilo = `
:root { --fondo: #ffffff; --borde: #d1d9e0; --texto: #1f2328; --suave: #59636e; --globo: #ffffff; --hueco: #dfe5ea;
  --dia: #ddf4ff; --tarde: #fff1cc; --nublado: #e4e8ed; --noche: #33426b; --sol: #ffd84d; --nube: #ffffff; --nubarron: #b6bfc9;
  --tierra: #efe0cd; --n0: #e3d0b9; --n1: #8fe0a4; --n2: #4ac26b; --n3: #2da44e }
@media (prefers-color-scheme: dark) {
  :root { --fondo: #0d1117; --borde: #3d444d; --texto: #f0f6fc; --suave: #9198a1; --globo: #30435e; --hueco: #2a313c;
    --dia: #17395e; --tarde: #4a3a14; --nublado: #2b333d; --noche: #0d1426; --sol: #d9a92e; --nube: #3d6491; --nubarron: #59636e;
    --tierra: #2a2019; --n0: #3a2d23; --n1: #1b6b33; --n2: #2ea043; --n3: #4ac26b }
}
.fondo { fill: var(--fondo) } .marco { fill: none; stroke: var(--borde) } .globo { fill: var(--globo) } .hueco { fill: var(--hueco) }
.cielo { fill: var(--dia) } .cielo.hambrienta { fill: var(--tarde) } .cielo.triste { fill: var(--nublado) } .cielo.dormida { fill: var(--noche) }
.sol { fill: var(--sol) } .luna { fill: #f3e3a2 } .nube { fill: var(--nube) } .nubarron { fill: var(--nubarron) } .lluvia { fill: #54aeff }
.loma { fill: #2da44e; opacity: .2 } .loma.dormida { fill: #0b1a14; opacity: .45 } .tierra { fill: var(--tierra) }
.n0 { fill: var(--n0) } .n1 { fill: var(--n1) } .n2, .n4 { fill: var(--n2) } .n3 { fill: var(--n3) }
.petalos { fill: #ff80c8 } .centros { fill: #ffd84d }
text { fill: var(--texto); font: 18px -apple-system, BlinkMacSystemFont, "Segoe UI",
  "Noto Sans", Helvetica, Arial, sans-serif }
.nombre { font-size: 26px; font-weight: 600 } .nombre.dormida { fill: #f0f6fc }
.etapa { font-size: 18px; font-weight: 400 }
.frase { font-size: 20px }
.titulo, .detalle { text-anchor: middle } .titulo { font-size: 30px; font-weight: 600 } .detalle { fill: var(--suave); font-size: 26px }
.comida { fill: #1a7f37; stroke: #ffffff; stroke-width: 1.5 }
.comida, .bocado { opacity: 0 }
@media (prefers-reduced-motion: no-preference) {
  .ojos { animation: parpadear 7s step-end infinite }
  .mascota.contenta { animation: saltar 7s step-end infinite }
  .comida { animation: volar 7s step-end infinite }
  .bocado { animation: masticar 7s step-end infinite }
  .gota { animation: caer 2.4s step-end infinite }
  .lluvia { animation: llover 1.2s step-end infinite }
  .zeta { animation: 4s step-end infinite }
  .mascota.esperando { animation: tambalear 4s ease-in-out infinite }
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
@keyframes llover { 0% { transform: none } 33% { transform: translateY(9px) } 66% { transform: translateY(18px) } }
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

// esquina es la esquina superior izquierda de una casilla de la cuadrícula.
func esquina(columna, fila int) (x, y int) {
	return margen + columna*paso - 1, suelo + fila*paso - 1
}

// trazo recorre las casillas de un dibujo que llevan una letra. Las que van seguidas
// forman una sola pieza, para que no quede ninguna rendija entre ellas.
func trazo(filas []string, columna, fila int, letra byte) string {
	var d strings.Builder
	for f, letras := range filas {
		for c := 0; c < len(letras); c++ {
			seguidas := 0
			for c+seguidas < len(letras) && letras[c+seguidas] == letra {
				seguidas++
			}
			if seguidas > 0 {
				x, y := esquina(columna+c, fila+f)
				fmt.Fprintf(&d, "M%d %dh%dv%dh-%dz", x, y, seguidas*paso, paso, seguidas*paso)
				c += seguidas
			}
		}
	}
	return d.String()
}

// pintar pinta un dibujo con su esquina superior izquierda en (columna, fila).
func pintar(filas []string, columna, fila int, colores []pintura) string {
	var svg strings.Builder
	for _, p := range colores {
		if d := trazo(filas, columna, fila, p.letra); d != "" {
			fmt.Fprintf(&svg, `<path fill="%s" d="%s"/>`, p.color, d)
		}
	}
	return svg.String()
}

// llevaGorro dice si es Navidad.
func llevaGorro(hoy time.Time) bool {
	return hoy.Month() == time.December && hoy.Day() >= 15 || hoy.Month() == time.January && hoy.Day() <= 6
}

func pintarMascota(e Estado, hoy time.Time) string {
	etapa := etapas[e.Etapa]
	gorro := etapa.gorro != nil && llevaGorro(hoy)
	cuerpo := leer(etapa.archivo)
	columna, fila := centro-len(cuerpo[0])/2, -len(cuerpo)
	colores := coloresCuerpo
	if !gorro { // con el gorro puesto, la flor no se ve
		colores = append(colores[:len(colores):len(colores)], coloresFlor...)
	}
	var palidos []pintura
	for _, p := range colores {
		palidos = append(palidos, pintura{p.letra, palidecer(p.color, palidez[e.Animo])})
	}

	var svg strings.Builder
	fmt.Fprintf(&svg, `<g class="mascota %s" shape-rendering="crispEdges" style="transform-origin: %gpx %dpx">`, e.Animo, margen+(centro+0.5)*paso-1, suelo)
	svg.WriteString(pintar(cuerpo, columna, fila, palidos))
	if etapa.cara == nil {
		return svg.String() + "</g>"
	}

	// La primera fila de la cara es la mitad de arriba de los ojos: al ocultarla, parpadea.
	cara := leer("cara-" + e.Animo)
	cx, cy := columna+etapa.cara[0], fila+etapa.cara[1]
	fmt.Fprintf(&svg, `<g class="ojos">%s`, pintar(cara[:1], cx, cy, coloresCara))
	for c, letra := range cara[0] {
		if letra == 'b' {
			x, y := esquina(cx+c, cy)
			fmt.Fprintf(&svg, `<rect fill="#ffffff" x="%d" y="%d" width="4" height="4"/>`, x+2, y+2)
		}
	}
	svg.WriteString("</g>")
	svg.WriteString(pintar(cara[1:], cx, cy+1, coloresCara))
	fmt.Fprintf(&svg, `<g class="gota">%s</g>`, pintar(cara, cx, cy, colorGota))
	if e.BocadosHoy > 0 {
		fmt.Fprintf(&svg, `<g class="bocado">%s</g>`, pintar(leer("cara-comiendo"), cx, cy, coloresCara))
	}
	if gorro {
		svg.WriteString(pintar(leer("gorro-"+etapa.archivo), columna+etapa.gorro[0], fila+etapa.gorro[1], coloresGorro))
	}
	svg.WriteString("</g>")

	if e.BocadosHoy > 0 { // el cuadradito de hoy sale del prado y vuela hasta la boca
		salida := int(hoy.Weekday())
		sube, cruza := (cy+2-salida)*paso+suelo-prado, (cx+4-(semanas-1))*paso
		fmt.Fprintf(&svg, `<g class="comida" style="--sube: %dpx; --cruza: %dpx">%s</g>`, sube, cruza, cuadradito(semanas-1, salida))
	}

	if e.Animo == "dormida" {
		zeta := pintar(leer("zeta"), 0, 0, colorZeta)
		x, y := esquina(columna+len(cuerpo[0]), cy-1)
		for i, escala := range []float64{0.35, 0.45, 0.55} {
			mover := fmt.Sprintf("translate(%d %d) scale(%g) translate(%d %d)", x+1+i*6, y-i*24, escala, 1-margen, 1-suelo)
			fmt.Fprintf(&svg, `<g class="zeta" style="animation-name: zeta%d"><g transform="%s">%s</g></g>`, i+1, mover, zeta)
		}
	}
	return svg.String()
}

// miles escribe un número con puntos: 1.234.567.
func miles(cantidad int) string {
	numero := strconv.Itoa(cantidad)
	for i := len(numero) - 3; i > 0; i -= 3 {
		numero = numero[:i] + "." + numero[i:]
	}
	return numero
}

func contar(cantidad int, singular, plural string) string {
	if cantidad == 1 {
		return "1 " + singular
	}
	return miles(cantidad) + " " + plural
}

// Una línea del bocadillo: 19 letras como mucho, sin cortar más palabras que las que no caben.
var lineaBocadillo = regexp.MustCompile(`.{1,19}(?:\s|$)|\S{19}`)

// pintarBocadillo pinta lo que dice la mascota, a la altura de su boca. Caben cuatro líneas.
func pintarBocadillo(e Estado, frase string) string {
	etapa := etapas[e.Etapa]
	filas := len(leer(etapa.archivo))
	boca := suelo - filas*paso/2 // el huevo no tiene boca: habla desde el centro
	if etapa.cara != nil {
		boca = suelo + (etapa.cara[1]-filas+2)*paso + paso/2
	}
	lineas := lineaBocadillo.FindAllString(frase, -1)
	altura := 25*len(lineas) + 22
	y := max(min(boca-altura/2, suelo-12-altura), 64)
	pico := min(boca, y+altura-20)

	var svg strings.Builder
	fmt.Fprintf(&svg, `<g class="globo" shape-rendering="crispEdges"><path d="M%d %dh206v4h4v4h4v%dh-4v4h-4v4h-206v-4h-4v-4h-4v-%dh4v-4h4z"/>`, margen+8, y, altura-16, altura-16)
	fmt.Fprintf(&svg, `<path d="M%d %dh6v6h6v6h-6v6h-6z"/></g>`, margen+222, pico-9)
	for i, linea := range lineas {
		fmt.Fprintf(&svg, `<text class="frase" x="%d" y="%d">%s</text>`, margen+16, y+29+25*i, html.EscapeString(strings.TrimSpace(linea)))
	}
	return svg.String()
}

// pintarPie pinta la barra que se llena hasta la etapa siguiente.
func pintarPie(e Estado) string {
	texto, llenos := contar(e.Total, "bocado", "bocados")+" en un año", 10
	switch {
	case e.Etapa == "huevo":
		texto, llenos = "1 commit para nacer", 0
	case e.Meta > 0:
		texto, llenos = miles(e.Total)+" de "+contar(e.Meta, "bocado", "bocados"), 10*e.Total/e.Meta
		if utf8.RuneCountInString(texto) <= 20 { // con números muy largos no cabe
			texto += " para crecer"
		}
	}
	var svg strings.Builder
	for i := range 10 {
		clase := "hueco"
		if i < llenos {
			clase = "n3"
		}
		fmt.Fprintf(&svg, `<rect class="%s" x="%d" y="%d" width="11" height="11" rx="2"/>`, clase, margen+13*i, pie+20)
	}
	fmt.Fprintf(&svg, `<text x="%d" y="%d">%s</text>`, margen+142, pie+32, texto)
	return svg.String()
}

// dibujar devuelve la tarjeta completa, lista para guardar como .svg.
func dibujar(e Estado, dias []Dia, nombre, frase string) string {
	encoger := "" // un nombre largo se hace más pequeño para no pisar a la mascota
	if letras := utf8.RuneCountInString(nombre); letras > 14 {
		encoger = fmt.Sprintf(` style="font-size: %.1fpx"`, 26*14/float64(letras))
	}
	return enmarcar(ancho, alto, nombre+": "+strings.ReplaceAll(frase, "\n", " "),
		pintarPaisaje(e.Animo),
		pintarPrado(dias),
		pintarMascota(e, dias[len(dias)-1].Fecha),
		fmt.Sprintf(`<text class="nombre %s"%s x="%d" y="46">%s<tspan class="etapa" dx="9">%s</tspan></text>`, e.Animo, encoger, margen, html.EscapeString(nombre), e.Etapa),
		pintarBocadillo(e, frase),
		pintarPie(e),
	)
}

// enmarcar junta las partes de una imagen y le pone fondo, borde y esquinas redondeadas.
func enmarcar(ancho, alto int, titulo string, partes ...string) string {
	return strings.Join([]string{
		fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="titulo">`, ancho, alto, ancho, alto),
		fmt.Sprintf(`<title id="titulo">%s</title>`, html.EscapeString(titulo)),
		"<style>" + estilo + "</style>",
		fmt.Sprintf(`<clipPath id="recorte"><rect width="%d" height="%d" rx="6"/></clipPath>`, ancho, alto),
		`<g clip-path="url(#recorte)">`,
		fmt.Sprintf(`<rect class="fondo" width="%d" height="%d"/>`, ancho, alto),
		strings.Join(partes, "\n"),
		"</g>",
		fmt.Sprintf(`<rect class="marco" x="0.5" y="0.5" width="%d" height="%d" rx="6"/>`, ancho-1, alto-1),
		"</svg>",
		"",
	}, "\n")
}
