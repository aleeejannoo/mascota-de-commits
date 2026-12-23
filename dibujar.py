"""Convierte el estado de la mascota en un SVG hecho de cuadraditos."""

from datetime import timedelta
from html import escape
from pathlib import Path
from textwrap import wrap

DIBUJOS = Path(__file__).parent / "dibujos"

# Todo se coloca en una cuadrícula como la del gráfico de GitHub. La fila 0 es
# la primera del prado y la mascota ocupa las filas negativas, justo encima.
LADO = 7  # tamaño de cada cuadradito, en píxeles
PASO = 9  # distancia entre un cuadradito y el siguiente
MARGEN = 24
SEMANAS = 48  # columnas del prado
CENTRO = 35  # columna sobre la que se planta la mascota
SUELO = MARGEN + 21 * PASO  # 20 filas para la mascota y una más para que salte
ANCHO = 2 * MARGEN + SEMANAS * PASO - (PASO - LADO)
ALTO = SUELO + 7 * PASO - (PASO - LADO) + MARGEN

# Archivo de cada etapa y dónde lleva la cara (columna y fila dentro del dibujo).
ETAPAS = {
    "huevo": ("huevo", None),
    "bebé": ("bebe", (2, 6)),
    "joven": ("joven", (3, 7)),
    "adulta": ("adulta", (5, 10)),
}

# Qué color pinta cada letra de los archivos de dibujos/.
COLORES_CUERPO = {
    "#": "#1a7f37",  # contorno
    "o": "#6fdd8b",  # piel
    "+": "#4ac26b",  # sombra
    "-": "#aceebb",  # barriga y brillos
    "h": "#2da44e",  # hojas
    "p": "#ff80c8",  # pétalos
    "a": "#eac54f",  # centro de la flor
    "b": "#ffffff",  # cáscara del huevo
}
COLORES_CARA = {
    "n": "#1f2328",  # ojos y boca
    "b": "#1f2328",  # el trozo del ojo que lleva el brillo
    "r": "#ff80c8",  # mofletes y lengua
}
COLOR_BRILLO = {"b": "#ffffff"}
COLOR_GOTA = {"g": "#54aeff"}
COLOR_ZETA = {"z": "#818b98"}

# Cuánto color pierde según el ánimo: 0 es todo su color y 1, gris.
PALIDEZ = {"esperando": 0, "contenta": 0, "hambrienta": 0.35, "triste": 0.65, "dormida": 1}

ESTILO = """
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
"""


def leer(nombre):
    """Lee un dibujo: una lista de filas de texto."""
    return (DIBUJOS / f"{nombre}.txt").read_text(encoding="utf-8").split()


def palidecer(color, cuanto):
    """Acerca un color a su gris equivalente."""
    canales = [int(color[i : i + 2], 16) for i in (1, 3, 5)]
    gris = 0.3 * canales[0] + 0.59 * canales[1] + 0.11 * canales[2]
    return "#" + "".join(f"{round(c + (gris - c) * cuanto):02x}" for c in canales)


def cuadradito(columna, fila, lado=LADO):
    centrar = (LADO - lado) // 2
    x, y = MARGEN + columna * PASO + centrar, SUELO + fila * PASO + centrar
    return f'<rect x="{x}" y="{y}" width="{lado}" height="{lado}" rx="1.5"/>'


def pintar(filas, columna, fila, colores, lado=LADO):
    """Pinta un dibujo con su esquina superior izquierda en (columna, fila)."""
    grupos = []
    for simbolo, color in colores.items():
        cuadraditos = [
            cuadradito(columna + c, fila + f, lado)
            for f, letras in enumerate(filas)
            for c, letra in enumerate(letras)
            if letra == simbolo
        ]
        if cuadraditos:
            grupos.append(f'<g fill="{color}" stroke="{color}">{"".join(cuadraditos)}</g>')
    return "".join(grupos)


def fila_del_dia(fecha):
    """Como en GitHub, la semana empieza en domingo (fila 0)."""
    return (fecha.weekday() + 1) % 7


def pintar_prado(dias):
    """Las últimas semanas de contribuciones, que hacen de suelo."""
    def domingo(fecha):
        return fecha - timedelta(days=fila_del_dia(fecha))

    niveles = ["", "", "", "", ""]
    for dia in dias:
        columna = SEMANAS - 1 - (domingo(dias[-1].fecha) - domingo(dia.fecha)).days // 7
        if columna >= 0:
            niveles[dia.nivel] += cuadradito(columna, fila_del_dia(dia.fecha))
    return "".join(f'<g class="n{nivel}">{cuadraditos}</g>' for nivel, cuadraditos in enumerate(niveles))


def pintar_mascota(estado, hoy):
    archivo, sitio_cara = ETAPAS[estado.etapa]
    cuerpo = leer(archivo)
    columna, fila = CENTRO - len(cuerpo[0]) // 2, -len(cuerpo)
    colores = {letra: palidecer(color, PALIDEZ[estado.animo]) for letra, color in COLORES_CUERPO.items()}

    base = f"{MARGEN + CENTRO * PASO + LADO / 2}px {SUELO}px"
    partes = [f'<g class="mascota {estado.animo}" style="transform-origin: {base}">', pintar(cuerpo, columna, fila, colores)]
    if sitio_cara is None:
        return "".join(partes) + "</g>"

    # La primera fila de la cara es la mitad de arriba de los ojos: al ocultarla, parpadea.
    cara = leer(f"cara-{estado.animo}")
    x, y = columna + sitio_cara[0], fila + sitio_cara[1]
    ojos = pintar(cara[:1], x, y, COLORES_CARA) + pintar(cara[:1], x, y, COLOR_BRILLO, lado=3)
    partes.append(f'<g class="ojos">{ojos}</g>')
    partes.append(pintar(cara[1:], x, y + 1, COLORES_CARA))
    partes.append(f'<g class="gota">{pintar(cara, x, y, COLOR_GOTA)}</g>')
    if estado.bocados_hoy:
        partes.append(f'<g class="bocado">{pintar(leer("cara-comiendo"), x, y, COLORES_CARA)}</g>')
    partes.append("</g>")

    if estado.bocados_hoy:  # el cuadradito de hoy sale del prado y vuela hasta la boca
        salida = fila_del_dia(hoy)
        sube, cruza = (y + 2 - salida) * PASO, (x + 4 - (SEMANAS - 1)) * PASO
        comida = cuadradito(SEMANAS - 1, salida)
        partes.append(f'<g class="comida" style="--sube: {sube}px; --cruza: {cruza}px">{comida}</g>')

    if estado.animo == "dormida":
        zeta = pintar(leer("zeta"), 0, 0, COLOR_ZETA)
        for i, escala in enumerate((0.45, 0.6, 0.75)):
            zx = MARGEN + (columna + len(cuerpo[0]) - 1) * PASO + i * 10
            zy = SUELO + (fila + 5) * PASO - i * 26
            mover = f"translate({zx} {zy}) scale({escala}) translate({-MARGEN} {-SUELO})"
            partes.append(f'<g class="zeta" style="animation-name: zeta{i + 1}"><g transform="{mover}">{zeta}</g></g>')
    return "".join(partes)


def contar(cantidad, singular, plural):
    return f"{cantidad:,} {singular if cantidad == 1 else plural}".replace(",", ".")


def pintar_textos(estado, nombre, frase):
    lineas = [trozo for linea in frase.splitlines() for trozo in wrap(linea, 26)]
    alto = 20 * len(lineas) + 20
    pico = 60 + alto - 28
    partes = [
        f'<text class="nombre" x="{MARGEN}" y="44">{escape(nombre)}'
        f'<tspan class="detalle" dx="8">{estado.etapa}</tspan></text>',
        f'<rect class="n0" x="{MARGEN}" y="60" width="214" height="{alto}" rx="8"/>',
        f'<path class="n0" d="M237 {pico}l11 9l-11 9z"/>',
    ]
    partes += [f'<text x="{MARGEN + 14}" y="{85 + 20 * i}">{escape(linea)}</text>' for i, linea in enumerate(lineas)]

    if estado.etapa == "huevo":
        resumen, meta = "Aún no ha probado bocado", "1 bocado para nacer"
    else:
        racha = f"Racha de {contar(estado.racha, 'día', 'días')}" if estado.racha else "Sin racha"
        resumen = f"{racha} · {contar(estado.total, 'bocado', 'bocados')}"
        meta = f"{contar(estado.faltan, 'bocado', 'bocados')} para crecer" if estado.faltan else "Ya es adulta"
    partes.append(f'<text class="detalle" x="{MARGEN}" y="170">{resumen}</text>')
    llenos = int(10 * estado.progreso)  # hacia abajo: solo se llena al llegar
    partes += [f'<g class="n{3 if i < llenos else 0}">{cuadradito(i, -3)}</g>' for i in range(10)]
    partes.append(f'<text class="detalle" x="{MARGEN + 10 * PASO + 8}" y="{SUELO - 3 * PASO + LADO}">{meta}</text>')
    return "".join(partes)


def dibujar(estado, dias, nombre, frase):
    """Devuelve la tarjeta completa, lista para guardar como .svg."""
    return "\n".join([
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{ANCHO}" height="{ALTO}" '
        f'viewBox="0 0 {ANCHO} {ALTO}" role="img" aria-labelledby="titulo">',
        f'<title id="titulo">{escape(nombre)}: {escape(" ".join(frase.split()))}</title>',
        f"<style>{ESTILO}</style>",
        f'<rect class="tarjeta" x="0.5" y="0.5" width="{ANCHO - 1}" height="{ALTO - 1}" rx="6"/>',
        pintar_textos(estado, nombre, frase),
        pintar_prado(dias),
        pintar_mascota(estado, dias[-1].fecha),
        "</svg>",
        "",
    ])
