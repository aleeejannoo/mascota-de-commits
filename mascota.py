"""Una mascota que come commits.

Lee las contribuciones de un usuario de GitHub, decide cómo se encuentra la
mascota y la dibuja en mascota.svg. No hay que instalar nada aparte de Python.
"""

import argparse
import json
import os
import urllib.error
import urllib.request
from dataclasses import dataclass
from datetime import date
from itertools import takewhile
from pathlib import Path

from dibujar import contar, dibujar

CARPETA = Path(__file__).parent
API = os.environ.get("GITHUB_GRAPHQL_URL", "https://api.github.com/graphql")

# Días sin comer a partir de los que cambia de ánimo.
HAMBRIENTA_DESDE = 2
TRISTE_DESDE = 4
DORMIDA_DESDE = 10

CONSULTA = """
query($usuario: String!) {
  user(login: $usuario) {
    contributionsCollection {
      contributionCalendar {
        weeks { contributionDays { date contributionCount contributionLevel } }
      }
    }
  }
}
"""
NIVELES = ["NONE", "FIRST_QUARTILE", "SECOND_QUARTILE", "THIRD_QUARTILE", "FOURTH_QUARTILE"]


@dataclass(frozen=True)
class Dia:
    fecha: date
    bocados: int  # contribuciones de ese día
    nivel: int  # intensidad del verde en GitHub, de 0 a 4


@dataclass(frozen=True)
class Estado:
    etapa: str
    animo: str
    bocados_hoy: int
    dias_sin_comer: int
    racha: int
    total: int
    faltan: int  # bocados hasta la siguiente etapa; 0 si ya no crece más
    progreso: float  # camino recorrido hasta la siguiente etapa, de 0 a 1


def pedir_dias(usuario, token):
    """Pide a GitHub el último año de contribuciones, del día más antiguo a hoy."""
    peticion = urllib.request.Request(
        API,
        data=json.dumps({"query": CONSULTA, "variables": {"usuario": usuario}}).encode(),
        headers={"Authorization": f"Bearer {token}", "User-Agent": "mascota-de-commits"},
    )
    try:
        with urllib.request.urlopen(peticion, timeout=30) as respuesta:
            datos = json.load(respuesta)
    except urllib.error.HTTPError as error:
        raise SystemExit(f"GitHub ha rechazado la petición ({error.code} {error.reason}).")
    except urllib.error.URLError as error:
        raise SystemExit(f"No he podido conectar con GitHub: {error.reason}")
    if datos.get("errors"):
        raise SystemExit(f"GitHub ha respondido con un error: {datos['errors'][0]['message']}")

    semanas = datos["data"]["user"]["contributionsCollection"]["contributionCalendar"]["weeks"]
    return [
        Dia(date.fromisoformat(d["date"]), d["contributionCount"], NIVELES.index(d["contributionLevel"]))
        for semana in semanas
        for d in semana["contributionDays"]
    ]


def calcular_estado(dias, config):
    """Resume el último año en lo que hace falta para dibujar la mascota."""
    recientes = [dia.bocados for dia in reversed(dias)]  # de hoy hacia atrás
    total = sum(recientes)
    sin_comer = len(list(takewhile(lambda bocados: bocados == 0, recientes)))
    # El día de hoy aún no ha terminado: si está vacío, todavía no rompe la racha.
    desde = recientes if recientes[0] else recientes[1:]
    racha = len(list(takewhile(lambda bocados: bocados > 0, desde)))

    if total == 0:
        etapa, inicio, fin = "huevo", 0, 1
    elif total < config["joven_desde"]:
        etapa, inicio, fin = "bebé", 0, config["joven_desde"]
    elif total < config["adulta_desde"]:
        etapa, inicio, fin = "joven", config["joven_desde"], config["adulta_desde"]
    else:
        etapa, inicio, fin = "adulta", 0, total

    if total == 0:
        animo = "esperando"
    elif sin_comer >= DORMIDA_DESDE:
        animo = "dormida"
    elif sin_comer >= TRISTE_DESDE:
        animo = "triste"
    elif sin_comer >= HAMBRIENTA_DESDE:
        animo = "hambrienta"
    else:
        animo = "contenta"

    return Estado(
        etapa=etapa,
        animo=animo,
        bocados_hoy=recientes[0],
        dias_sin_comer=sin_comer,
        racha=racha,
        total=total,
        faltan=fin - total,
        progreso=(total - inicio) / (fin - inicio),
    )


def frase(estado):
    """Lo que dice la mascota. Cada \\n es un salto de línea en el bocadillo."""
    if estado.animo == "esperando":
        return "Toc, toc. Sácame de aquí\ncon tu primer commit."
    if estado.animo == "hambrienta":
        return f"Llevo {estado.dias_sin_comer} días sin comer.\n¿Me das un commit?"
    if estado.animo == "triste":
        return f"Llevo {estado.dias_sin_comer} días sin comer.\n¿Te has olvidado de mí?"
    if estado.animo == "dormida":
        return f"Zzz... {estado.dias_sin_comer} días sin comer.\nUn commit y me despierto."
    if estado.bocados_hoy and estado.racha >= 7:
        return f"¡{estado.racha} días seguidos!\nQué buena vida."
    if estado.bocados_hoy:
        return f"¡Ñam!\nHoy llevo {contar(estado.bocados_hoy, 'bocado', 'bocados')}."
    if estado.racha >= 3:
        return f"Racha de {estado.racha} días.\n¿La seguimos hoy?"
    return "Ayer cené bien.\n¿Qué hay hoy?"


def main():
    parser = argparse.ArgumentParser(description="Dibuja tu mascota según tus contribuciones de GitHub.")
    parser.add_argument("--usuario", default=os.environ.get("GITHUB_REPOSITORY_OWNER"), help="tu usuario de GitHub")
    args = parser.parse_args()
    token = os.environ.get("GITHUB_TOKEN")
    if not args.usuario:
        parser.error("dime de quién es la mascota con --usuario")
    if not token:
        parser.error("falta la variable de entorno GITHUB_TOKEN")

    config = json.loads((CARPETA / "config.json").read_text(encoding="utf-8"))
    dias = pedir_dias(args.usuario, token)
    estado = calcular_estado(dias, config)
    dice = frase(estado)
    svg = dibujar(estado, dias, config["nombre"], dice)
    (CARPETA / "mascota.svg").write_text(svg, encoding="utf-8", newline="\n")
    print(f"{config['nombre']} ({estado.etapa}):", *dice.splitlines())


if __name__ == "__main__":
    main()
