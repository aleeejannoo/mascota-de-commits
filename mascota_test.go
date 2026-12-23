// Pruebas: ejecuta `go test` en esta carpeta.

package main

import (
	"encoding/xml"
	"slices"
	"strings"
	"testing"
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
		total  int
		etapa  string
		faltan int
	}{
		{0, "huevo", 1}, {1, "bebé", 49}, {49, "bebé", 1}, {50, "joven", 200},
		{249, "joven", 1}, {250, "adulta", 0}, {5000, "adulta", 0},
	}
	for _, caso := range casos {
		estado := estadoDe(caso.total)
		if estado.Etapa != caso.etapa || estado.Faltan != caso.faltan {
			t.Errorf("con %d bocados es %s y le faltan %d, esperaba %s y %d",
				caso.total, estado.Etapa, estado.Faltan, caso.etapa, caso.faltan)
		}
		if estado.Progreso < 0 || estado.Progreso > 1 {
			t.Errorf("con %d bocados el progreso es %g, esperaba entre 0 y 1", caso.total, estado.Progreso)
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
	dias := ultimosDias(1)
	svg := dibujar(calcularEstado(dias, configDePrueba), dias, `Pan & <"Tomate">`, "Hola")
	if err := xml.Unmarshal([]byte(svg), &struct{}{}); err != nil {
		t.Error(err)
	}
	if !strings.Contains(svg, "Pan &amp; &lt;") {
		t.Error("el nombre no aparece escapado")
	}
}
