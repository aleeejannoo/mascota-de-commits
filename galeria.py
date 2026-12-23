"""Dibuja la mascota en todos sus estados con datos inventados, sin conexión.

Úsalo para ver los cambios que hagas en dibujos/ o en dibujar.py:
ejecuta `python galeria.py` y abre galeria/index.html en el navegador.
"""

import json
import math
import random
from datetime import date, timedelta
from pathlib import Path

from dibujar import dibujar
from mascota import Dia, calcular_estado, frase

CARPETA = Path(__file__).parent
SALIDA = CARPETA / "galeria"
HOY = date(2026, 12, 23)  # fija, para que la galería no cambie cada día

# Nombre del archivo: bocados en el último año, días sin comer y días seguidos
# que comió justo antes.
EJEMPLOS = {
    "huevo": (0, 0, 0),
    "bebe": (28, 0, 4),
    "joven": (140, 1, 5),
    "adulta": (620, 0, 12),
    "hambrienta": (36, 3, 2),
    "triste": (110, 6, 1),
    "dormida": (300, 23, 4),
}


def inventar_dias(total, sin_comer, racha):
    """Reparte los bocados por el año, con más actividad cuanto más reciente."""
    azar = random.Random(4)
    cuentas = [0] * 365  # cuentas[0] es hoy
    for i in range(racha):
        cuentas[sin_comer + i] = 1
    while sum(cuentas) < total:
        i = int(azar.triangular(sin_comer, min(365, sin_comer + total), sin_comer))
        if i != sin_comer + racha:  # el hueco que marca dónde empezó la racha
            cuentas[i] += 1
    maximo = max(cuentas) or 1
    return [
        Dia(HOY - timedelta(days=i), cuentas[i], math.ceil(4 * cuentas[i] / maximo))
        for i in reversed(range(365))
    ]


def main():
    config = json.loads((CARPETA / "config.json").read_text(encoding="utf-8"))
    SALIDA.mkdir(exist_ok=True)
    imagenes = []
    for archivo, (total, sin_comer, racha) in EJEMPLOS.items():
        dias = inventar_dias(total, sin_comer, racha)
        estado = calcular_estado(dias, config)
        svg = dibujar(estado, dias, config["nombre"], frase(estado))
        (SALIDA / f"{archivo}.svg").write_text(svg, encoding="utf-8", newline="\n")
        imagenes.append(f'<img src="{archivo}.svg" alt="{estado.etapa}, {estado.animo}">')
    cabecera = (
        '<!doctype html>\n<meta charset="utf-8">\n<title>Galería</title>\n'
        '<meta name="color-scheme" content="light dark">\n'
    )
    pagina = cabecera + "\n".join(imagenes) + "\n"
    (SALIDA / "index.html").write_text(pagina, encoding="utf-8", newline="\n")
    print(f"{len(imagenes)} dibujos en {SALIDA / 'index.html'}")


if __name__ == "__main__":
    main()
