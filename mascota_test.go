// Pruebas: ejecuta `go test` en esta carpeta.

package main

import (
	"bytes"
	"debug/pe"
	"encoding/xml"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

var configDePrueba = Config{Nombre: "Comi", JovenDesde: 50, AdultaDesde: 250}

// ultimosDias es un año de calendario que acaba con estos bocados; los últimos son los de hoy.
func ultimosDias(bocados ...int) []Dia {
	dias := make([]Dia, 365)
	for i := range dias {
		dias[i].Fecha = hoyDeMentira.AddDate(0, 0, i-364)
	}
	for i, n := range bocados {
		dia := &dias[len(dias)-len(bocados)+i]
		dia.Bocados, dia.Nivel = n, min(n, 4)
	}
	return dias
}

// comerYEsperar es un día con bocados seguido de unos cuantos días vacíos.
func comerYEsperar(bocados, dias int) []int {
	return append([]int{bocados}, make([]int, dias)...)
}

func estadoDe(bocados ...int) Estado {
	return calcularEstado(ultimosDias(bocados...), configDePrueba)
}

func TestRacha(t *testing.T) {
	casos := []struct {
		nombre  string
		bocados []int
		racha   int
	}{
		{"cuenta los días seguidos, incluido hoy", []int{5, 0, 1, 2, 3}, 3},
		{"hoy vacío todavía no la rompe", []int{1, 1, 1, 0}, 3},
		{"ayer vacío sí la rompe", []int{1, 1, 0, 0}, 0},
		{"un año entero", slices.Repeat([]int{1}, 365), 365},
	}
	for _, caso := range casos {
		if racha := estadoDe(caso.bocados...).Racha; racha != caso.racha {
			t.Errorf("%s: racha de %d, esperaba %d", caso.nombre, racha, caso.racha)
		}
	}
}

func TestAnimo(t *testing.T) {
	casos := []struct {
		dias  int
		animo string
	}{
		{0, "contenta"}, {1, "contenta"}, {2, "hambrienta"}, {3, "hambrienta"},
		{4, "triste"}, {9, "triste"}, {10, "dormida"}, {300, "dormida"},
	}
	for _, caso := range casos {
		estado := estadoDe(comerYEsperar(1, caso.dias)...)
		if estado.DiasSinComer != caso.dias {
			t.Errorf("cuenta %d días sin comer, esperaba %d", estado.DiasSinComer, caso.dias)
		}
		if estado.Animo != caso.animo {
			t.Errorf("a los %d días está %s, esperaba %s", caso.dias, estado.Animo, caso.animo)
		}
	}
}

func TestEtapa(t *testing.T) {
	casos := []struct {
		total int
		etapa string
		meta  int
	}{
		{0, "huevo", 1}, {1, "bebé", 50}, {49, "bebé", 50}, {50, "joven", 250},
		{249, "joven", 250}, {250, "adulta", 0}, {5000, "adulta", 0},
	}
	for _, caso := range casos {
		if estado := estadoDe(caso.total); estado.Etapa != caso.etapa || estado.Meta != caso.meta {
			t.Errorf("con %d bocados es %s y su meta es %d, esperaba %s y %d",
				caso.total, estado.Etapa, estado.Meta, caso.etapa, caso.meta)
		}
	}
}

func TestUltimaComida(t *testing.T) { // hoyDeMentira es miércoles
	for dias, esperado := range map[int]string{0: "miércoles", 1: "martes", 3: "domingo", 4: "sábado", 9: "lunes"} {
		if dia := semana[estadoDe(comerYEsperar(1, dias)...).UltimaComida.Weekday()]; dia != esperado {
			t.Errorf("tras %d días sin comer, dice que comió el %s y esperaba el %s", dias, dia, esperado)
		}
	}
}

func TestLasFrasesCabenEnElBocadillo(t *testing.T) {
	for _, bocados := range [][]int{
		{0}, {1}, {1234}, {1, 0}, {1, 1, 1, 0}, slices.Repeat([]int{1}, 365), append(slices.Repeat([]int{1}, 364), 0),
		comerYEsperar(1, hambrientaDesde), comerYEsperar(1, tristeDesde), comerYEsperar(1, 364),
	} {
		dice := frase(estadoDe(bocados...))
		if lineas := lineaBocadillo.FindAllString(dice, -1); len(lineas) > 4 {
			t.Errorf("%q ocupa %d líneas y solo caben 4", dice, len(lineas))
		}
	}
}

func TestGorro(t *testing.T) {
	for fecha, gorro := range map[string]bool{
		"2026-12-14": false, "2026-12-15": true, "2026-12-31": true,
		"2027-01-01": true, "2027-01-06": true, "2027-01-07": false,
		"2027-01-15": false, "2027-07-01": false,
	} {
		hoy, err := time.Parse(time.DateOnly, fecha)
		if err != nil {
			t.Fatal(err)
		}
		for etapa, conGorro := range map[string]bool{"huevo": false, "bebé": gorro, "joven": gorro, "adulta": gorro} {
			svg := pintarMascota(Estado{Etapa: etapa, Animo: "contenta"}, hoy)
			if strings.Contains(svg, coloresGorro[0].color) != conGorro {
				t.Errorf("el %s, llevar gorro (%s) debería ser %t", fecha, etapa, conGorro)
			}
		}
	}
}

func TestPie(t *testing.T) {
	casos := []struct {
		estado Estado
		texto  string
		llenos int
	}{
		{Estado{Etapa: "huevo", Meta: 1}, "1 commit para nacer", 0},
		{Estado{Etapa: "bebé", Total: 1, Meta: 50}, "1 de 50 bocados para crecer", 0},
		{Estado{Etapa: "joven", Total: 249, Meta: 250}, "249 de 250 bocados para crecer", 9},
		{Estado{Etapa: "joven", Total: 1234, Meta: 10000}, "1.234 de 10.000 bocados", 1},
		{Estado{Etapa: "adulta", Total: 1234}, "1.234 bocados en un año", 10},
	}
	for _, caso := range casos {
		svg := pintarPie(caso.estado)
		if llenos := strings.Count(svg, `class="n3"`); llenos != caso.llenos || !strings.Contains(svg, ">"+caso.texto+"<") {
			t.Errorf("con %+v salen %d cuadraditos llenos y %s; esperaba %d y %q", caso.estado, llenos, svg, caso.llenos, caso.texto)
		}
	}
}

func TestBocadillo(t *testing.T) {
	for frase, lineas := range map[string][]string{
		"Hola":                                 {"Hola"},
		"Hola,\n¿qué tal?":                     {"Hola,", "¿qué tal?"},
		"Una frase larga se reparte sola":      {"Una frase larga se", "reparte sola"},
		"Supercalifragilisticoespialidoso, sí": {"Supercalifragilisti", "coespialidoso, sí"},
		"<b> & \"yo\"":                         {"&lt;b&gt; &amp; &#34;yo&#34;"},
	} {
		svg := pintarBocadillo(Estado{Etapa: "bebé"}, frase)
		for _, linea := range lineas {
			if !strings.Contains(svg, ">"+linea+"</text>") {
				t.Errorf("%q no se reparte en %q: %s", frase, lineas, svg)
			}
		}
		if n := strings.Count(svg, "<text"); n != len(lineas) {
			t.Errorf("%q ocupa %d líneas, esperaba %d", frase, n, len(lineas))
		}
	}
}

func TestContar(t *testing.T) {
	casos := map[int]string{0: "0 días", 1: "1 día", 999: "999 días", 1000: "1.000 días", 1234567: "1.234.567 días"}
	for cantidad, esperado := range casos {
		if texto := contar(cantidad, "día", "días"); texto != esperado {
			t.Errorf("contar(%d) = %q, esperaba %q", cantidad, texto, esperado)
		}
	}
}

func TestTodosLosEstadosDanUnSVGValido(t *testing.T) {
	for _, total := range []int{0, 10, 100, 1000} {
		for _, sinComer := range []int{0, 1, 2, 5, 20} {
			dias := ultimosDias(comerYEsperar(total, sinComer)...)
			estado := calcularEstado(dias, configDePrueba)
			svg := dibujar(estado, dias, "Comi", frase(estado))
			if err := xml.Unmarshal([]byte(svg), &struct{}{}); err != nil {
				t.Errorf("con %d bocados y %d días sin comer: %v", total, sinComer, err)
			}
		}
	}
}

func TestElNombrePuedeLlevarCualquierCaracter(t *testing.T) {
	config, err := interpretarConfig([]byte(`{"nombre": "Pan & <\"Tomate\">\n\u0007\uffff", "joven_desde": 50, "adulta_desde": 250}`))
	if err != nil {
		t.Fatal(err)
	}
	dias := ultimosDias(1)
	svg := dibujar(calcularEstado(dias, config), dias, config.Nombre, "Hola")
	if err := xml.Unmarshal([]byte(svg), &struct{}{}); err != nil {
		t.Error(err)
	}
	if !strings.Contains(svg, "Pan &amp; &lt;") {
		t.Error("el nombre no aparece escapado")
	}
}

func TestUnNombreLargoSeEncoge(t *testing.T) {
	dias := ultimosDias(1)
	for letras, encoge := range map[int]bool{4: false, 14: false, 15: true, 60: true} {
		svg := dibujar(calcularEstado(dias, configDePrueba), dias, strings.Repeat("ñ", letras), "Hola")
		if strings.Contains(svg, `<text class="nombre contenta" style="font-size:`) != encoge {
			t.Errorf("con %d letras, encogerse debería ser %t", letras, encoge)
		}
	}
}

func TestConfig(t *testing.T) {
	config, err := interpretarConfig([]byte(`{"nombre": "Comi", "joven_desde": 50, "adulta_desde": 250}`))
	if err != nil || config != configDePrueba {
		t.Errorf("la config de siempre da %+v y el error %v", config, err)
	}
	for nombre, texto := range map[string]string{
		"sin nombre":          `{"joven_desde": 50, "adulta_desde": 250}`,
		"sin joven_desde":     `{"nombre": "Comi", "adulta_desde": 250}`,
		"sin adulta_desde":    `{"nombre": "Comi", "joven_desde": 50}`,
		"un dato mal escrito": `{"nombre": "Comi", "joven_dsde": 50, "adulta_desde": 250}`,
		"los dos al revés":    `{"nombre": "Comi", "joven_desde": 250, "adulta_desde": 50}`,
		"una coma de más":     `{"nombre": "Comi", "joven_desde": 50, "adulta_desde": 250,}`,
	} {
		if config, err := interpretarConfig([]byte(texto)); err == nil {
			t.Errorf("%s: no avisa y da %+v", nombre, config)
		}
	}
}

// responder pone un GitHub de mentira que contesta siempre con estos días.
func responder(t *testing.T, dias string) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"data":{"user":{"contributionsCollection":{"contributionCalendar":{"weeks":[{"contributionDays":[%s]}]}}}}}`, dias)
	}))
	t.Cleanup(servidor.Close)
	t.Setenv("GITHUB_GRAPHQL_URL", servidor.URL)
}

func TestPedirDias(t *testing.T) {
	responder(t, `{"date":"2026-10-13","contributionCount":0,"contributionLevel":"NONE"},
		{"date":"2026-10-14","contributionCount":5,"contributionLevel":"FOURTH_QUARTILE"}`)
	dias, err := pedirDias("comi", "clave")
	if err != nil {
		t.Fatal(err)
	}
	if esperados := []Dia{{hoyDeMentira.AddDate(0, 0, -1), 0, 0}, {hoyDeMentira, 5, 4}}; !slices.Equal(dias, esperados) {
		t.Errorf("entiende %v, esperaba %v", dias, esperados)
	}
}

func TestPedirDiasAvisaDeLoQueNoEntiende(t *testing.T) {
	for nombre, respuesta := range map[string]string{
		"ningún día":             ``,
		"un nivel que no existe": `{"date":"2026-10-14","contributionCount":5,"contributionLevel":"FIFTH_QUARTILE"}`,
		"una fecha imposible":    `{"date":"2026-02-30","contributionCount":5,"contributionLevel":"NONE"}`,
	} {
		responder(t, respuesta)
		if dias, err := pedirDias("comi", "clave"); err == nil {
			t.Errorf("%s: no avisa y da %v", nombre, dias)
		}
	}
}

// casilla es un día del gráfico público de un perfil, tal como lo sirve GitHub.
func casilla(id, fecha, nivel, aviso string) string {
	return fmt.Sprintf(`<td tabindex="0" data-date="%s" id="%s" data-level="%s" role="gridcell"></td>
		<tool-tip id="tooltip-%s" for="%s" popover="manual" class="sr-only">%s on December 1st.</tool-tip>`, fecha, id, nivel, id, id, aviso)
}

func TestInterpretarGrafico(t *testing.T) {
	dias, err := interpretarGrafico(casilla("dia-3-0", "2026-10-14", "4", "1,234 contributions") +
		casilla("dia-1-0", "2026-10-12", "0", "No contributions") + casilla("dia-2-0", "2026-10-13", "1", "1 contribution"))
	if err != nil {
		t.Fatal(err)
	}
	if esperados := []Dia{{hoyDeMentira.AddDate(0, 0, -2), 0, 0}, {hoyDeMentira.AddDate(0, 0, -1), 1, 1}, {hoyDeMentira, 1234, 4}}; !slices.Equal(dias, esperados) {
		t.Errorf("entiende %v, esperaba %v", dias, esperados)
	}
	for nombre, pagina := range map[string]string{
		"una página sin gráfico": `<html>Hola</html>`,
		"una fecha imposible":    casilla("dia-1-0", "2026-02-30", "0", "No contributions"),
		"un nivel que no existe": casilla("dia-1-0", "2026-10-14", "5", "9 contributions"),
		"un aviso distinto":      casilla("dia-1-0", "2026-10-14", "1", "Una contribución"),
	} {
		if dias, err := interpretarGrafico(pagina); err == nil {
			t.Errorf("%s: no avisa y da %v", nombre, dias)
		}
	}
}

// ponerPerfil pone un GitHub de mentira en el que solo existe el perfil de comi.
func ponerPerfil(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/comi/contributions" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, casilla("dia-3-0", "2026-10-14", "4", "5 contributions"))
	}))
	t.Cleanup(servidor.Close)
	t.Setenv("GITHUB_SERVER_URL", servidor.URL)
}

func TestPedirGrafico(t *testing.T) {
	ponerPerfil(t)
	if dias, err := pedirGrafico("comi"); err != nil || !slices.Equal(dias, []Dia{{hoyDeMentira, 5, 4}}) {
		t.Errorf("entiende %v con el error %v", dias, err)
	}
	if _, err := pedirGrafico("nadie/../comi"); err == nil || !strings.Contains(err.Error(), "no encuentro a nadie/../comi") {
		t.Errorf("con un usuario que no existe da el error %v", err)
	}
}

func TestPagina(t *testing.T) {
	ponerPerfil(t)
	const tarjeta = `<img class="tarjeta"`
	for usuario, casos := range map[string]struct{ lleva, noLleva string }{
		"":                     {`name="usuario"`, tarjeta},
		"comi":                 {tarjeta, `role="alert"`},
		" @comi ":              {tarjeta, `role="alert"`},
		"nadie":                {"no encuentro a nadie en GitHub", tarjeta},
		`"><script>x</script>`: {"no encuentro a &#34;&gt;&lt;script&gt;x", "<script>x"},
	} {
		respuesta := httptest.NewRecorder()
		atender(respuesta, httptest.NewRequest(http.MethodGet, "/?usuario="+url.QueryEscape(usuario), nil))
		pagina := respuesta.Body.String()
		if !strings.Contains(pagina, casos.lleva) || strings.Contains(pagina, casos.noLleva) || !strings.HasSuffix(pagina, "\n") {
			t.Errorf("con el usuario %q esperaba %q y no %q: %s", usuario, casos.lleva, casos.noLleva, pagina)
		}
	}
}

func TestGuardarImagenEncuentraLosEstilos(t *testing.T) { // la página cambia dos estilos de la tarjeta antes de guardarla
	pagina, err := incluidos.ReadFile("pagina.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, cambio := range regexp.MustCompile(`\.replace\('([^']+)'`).FindAllStringSubmatch(string(pagina), -1) {
		if n := strings.Count(estilo, cambio[1]); n != 1 {
			t.Errorf("pagina.html busca %q en los estilos de la tarjeta y aparece %d veces", cambio[1], n)
		}
	}
}

func TestIcono(t *testing.T) {
	for _, lado := range ladosIcono {
		if imagen, err := png.DecodeConfig(bytes.NewReader(dibujarIcono(lado))); err != nil || imagen.Width != lado || imagen.Height != lado {
			t.Errorf("el icono de %d píxeles mide %d×%d, con el error %v", lado, imagen.Width, imagen.Height, err)
		}
	}
	archivo, err := pe.NewFile(bytes.NewReader(empaquetarIcono()))
	if err != nil {
		t.Fatal(err)
	}
	if recursos := archivo.Section(".rsrc"); recursos == nil || len(recursos.Relocs) != len(ladosIcono)+1 {
		t.Errorf("el archivo .syso no lleva los %d tamaños del icono y su lista: %+v", len(ladosIcono), recursos)
	}
}

func TestFuncionaEnCualquierCarpeta(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("config.json", []byte(`{"de": "otro programa"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("dibujos", 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := leerConfig(); err != nil {
		t.Error(err)
	}
	dias := ultimosDias(1)
	if svg := dibujar(calcularEstado(dias, configDePrueba), dias, "Comi", "Hola"); !strings.Contains(svg, "mascota") {
		t.Error("no dibuja a la mascota")
	}
}
