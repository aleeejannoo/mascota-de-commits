// El icono de comi.exe y de su página: la bebé contenta, en pequeño.

package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
)

// Los tamaños que usa Windows, en píxeles, según dónde y en qué pantalla enseñe el icono.
var ladosIcono = []int{16, 20, 24, 32, 40, 48, 64, 256}

// cuadrosDelIcono reparte los colores del icono en un cuadrado de casillas.
func cuadrosDelIcono() [][]color.NRGBA {
	bebe := etapas["bebé"]
	cuerpo, cara := leer(bebe.archivo), leer("cara-contenta")
	lado := max(16, len(cuerpo), len(cuerpo[0]))
	cuadros := make([][]color.NRGBA, lado)
	for i := range cuadros {
		cuadros[i] = make([]color.NRGBA, lado)
	}
	poner := func(filas []string, columna, fila int, colores []pintura) {
		for f, letras := range filas {
			for c := range len(letras) {
				for _, p := range colores {
					if p.letra == letras[c] {
						cuadro := color.NRGBA{A: 255}
						fmt.Sscanf(p.color, "#%2x%2x%2x", &cuadro.R, &cuadro.G, &cuadro.B)
						cuadros[fila+f][columna+c] = cuadro
					}
				}
			}
		}
	}
	columna, fila := (lado-len(cuerpo[0]))/2, (lado-len(cuerpo))/2
	poner(cuerpo, columna, fila, coloresCuerpo)
	poner(cuerpo, columna, fila, coloresFlor)
	poner(cara, columna+bebe.cara[0], fila+bebe.cara[1], coloresCara)
	poner(cara, columna+bebe.cara[0], fila+bebe.cara[1], []pintura{{'b', "#ffffff"}}) // el brillo de los ojos
	return cuadros
}

// dibujarIcono dibuja el icono en PNG, con tantos píxeles de lado. Cada píxel es la media
// de lo que tapa, así que también se ve bien cuando las casillas no caben justas.
func dibujarIcono(lado int) []byte {
	const muestras = 8 // por píxel, a lo ancho y a lo alto
	cuadros := cuadrosDelIcono()
	imagen := image.NewNRGBA(image.Rect(0, 0, lado, lado))
	for y := range lado {
		for x := range lado {
			var r, g, b, pintadas int
			for i := range muestras * muestras {
				f := (y*muestras + i/muestras) * len(cuadros) / (lado * muestras)
				c := (x*muestras + i%muestras) * len(cuadros) / (lado * muestras)
				if cuadro := cuadros[f][c]; cuadro.A > 0 {
					r, g, b, pintadas = r+int(cuadro.R), g+int(cuadro.G), b+int(cuadro.B), pintadas+1
				}
			}
			if pintadas > 0 {
				opaco := 255 * pintadas / (muestras * muestras)
				imagen.SetNRGBA(x, y, color.NRGBA{uint8(r / pintadas), uint8(g / pintadas), uint8(b / pintadas), uint8(opaco)})
			}
		}
	}
	var archivo bytes.Buffer
	if err := png.Encode(&archivo, imagen); err != nil {
		log.Fatal(err)
	}
	return archivo.Bytes()
}

// juntar pone unos datos detrás de otros, como los espera Windows: sin huecos y con los
// números empezando por su byte más pequeño.
func juntar(datos []byte, mas ...any) []byte {
	for _, m := range mas {
		var err error
		if datos, err = binary.Append(datos, binary.LittleEndian, m); err != nil {
			log.Fatal(err)
		}
	}
	return datos
}

// empaquetarIcono mete el icono en un archivo .syso, que es lo que go build sabe juntar con
// el programa. Dentro lleva cada tamaño por separado y, al final, la lista de todos.
// Windows los busca en un árbol de carpetas: primero por tipo, luego por número y luego por
// idioma. En ese orden van aquí las carpetas, después una ficha por archivo y los archivos.
func empaquetarIcono() []byte {
	var archivos [][]byte
	lista := juntar(nil, uint16(0), uint16(1), uint16(len(ladosIcono)))
	for i, lado := range ladosIcono {
		archivos = append(archivos, dibujarIcono(lado))
		medida := uint8(lado) // 256 no cabe y se queda en 0, que es justo como se escribe
		lista = juntar(lista, medida, medida, uint16(0), uint16(1), uint16(32), uint32(len(archivos[i])), uint16(i+1))
	}
	archivos = append(archivos, lista)

	const cabecera, entrada, ficha = 16, 8, 16 // lo que ocupa cada parte del árbol
	const esCarpeta = 1 << 31
	porImagen := cabecera + 2*entrada
	porLista := porImagen + cabecera + len(ladosIcono)*entrada
	porIdioma := porLista + cabecera + entrada
	fichas := porIdioma + len(archivos)*(cabecera+entrada)
	datos := fichas + len(archivos)*ficha

	var arbol []byte
	carpeta := func(entradas ...int) { // el número de cada cosa que contiene y dónde está
		arbol = juntar(arbol, [14]byte{}, uint16(len(entradas)/2))
		for _, e := range entradas {
			arbol = juntar(arbol, uint32(e))
		}
	}
	idioma := func(i int) int { return esCarpeta | porIdioma + i*(cabecera+entrada) }
	carpeta(3, esCarpeta|porImagen, 14, esCarpeta|porLista) // 3 son las imágenes y 14, las listas
	var numeros []int
	for i := range ladosIcono {
		numeros = append(numeros, i+1, idioma(i))
	}
	carpeta(numeros...)
	carpeta(1, idioma(len(ladosIcono)))
	for i := range archivos {
		carpeta(0, fichas+i*ficha)
	}
	var porAjustar []pe.Reloc // go build suma a estas posiciones el sitio donde coloca el árbol
	var contenido []byte
	for i, archivo := range archivos {
		porAjustar = append(porAjustar, pe.Reloc{VirtualAddress: uint32(fichas + i*ficha), Type: 3})
		arbol = juntar(arbol, uint32(datos+len(contenido)), uint32(len(archivo)), uint64(0))
		contenido = append(contenido, archivo...)
		contenido = append(contenido, make([]byte, -len(contenido)&7)...) // hasta el siguiente múltiplo de 8
	}
	arbol = append(arbol, contenido...)

	const cabeceras = 20 + 40
	nombre := [8]uint8{'.', 'r', 's', 'r', 'c'}
	ajustes := cabeceras + len(arbol)
	return juntar(nil,
		pe.FileHeader{Machine: pe.IMAGE_FILE_MACHINE_AMD64, NumberOfSections: 1,
			PointerToSymbolTable: uint32(ajustes + 10*len(porAjustar)), NumberOfSymbols: 1},
		pe.SectionHeader32{Name: nombre, SizeOfRawData: uint32(len(arbol)), PointerToRawData: cabeceras,
			PointerToRelocations: uint32(ajustes), NumberOfRelocations: uint16(len(porAjustar)),
			Characteristics: pe.IMAGE_SCN_CNT_INITIALIZED_DATA | pe.IMAGE_SCN_MEM_READ},
		arbol, porAjustar,
		pe.COFFSymbol{Name: nombre, SectionNumber: 1, StorageClass: 3},
		uint32(4), // aquí irían los nombres largos, pero no hay ninguno
	)
}

func guardarIcono() error {
	return os.WriteFile("icono_windows_amd64.syso", empaquetarIcono(), 0o644)
}
