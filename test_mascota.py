"""Pruebas: ejecuta `python -m unittest` en esta carpeta."""

import unittest
import xml.dom.minidom
from datetime import date, timedelta

from dibujar import dibujar
from mascota import Dia, calcular_estado, frase

CONFIG = {"nombre": "Comi", "joven_desde": 50, "adulta_desde": 250}
HOY = date(2026, 12, 23)


def ultimos_dias(*bocados):
    """Un año de calendario que acaba con estos días; el último es hoy."""
    cuentas = [0] * (365 - len(bocados)) + list(bocados)
    return [Dia(HOY - timedelta(days=364 - i), n, min(n, 4)) for i, n in enumerate(cuentas)]


def estado_de(*bocados):
    return calcular_estado(ultimos_dias(*bocados), CONFIG)


class Racha(unittest.TestCase):
    def test_cuenta_los_dias_seguidos_incluido_hoy(self):
        self.assertEqual(estado_de(5, 0, 1, 2, 3).racha, 3)

    def test_hoy_vacio_todavia_no_la_rompe(self):
        self.assertEqual(estado_de(1, 1, 1, 0).racha, 3)

    def test_ayer_vacio_si_la_rompe(self):
        self.assertEqual(estado_de(1, 1, 0, 0).racha, 0)

    def test_un_anio_entero(self):
        self.assertEqual(estado_de(*[1] * 365).racha, 365)


class Animo(unittest.TestCase):
    def test_cambia_con_los_dias_sin_comer(self):
        for dias, animo in [
            (0, "contenta"), (1, "contenta"), (2, "hambrienta"), (3, "hambrienta"),
            (4, "triste"), (9, "triste"), (10, "dormida"), (300, "dormida"),
        ]:
            with self.subTest(dias=dias):
                estado = estado_de(1, *[0] * dias)
                self.assertEqual(estado.dias_sin_comer, dias)
                self.assertEqual(estado.animo, animo)


class Etapa(unittest.TestCase):
    def test_crece_con_los_bocados(self):
        for total, etapa, faltan in [
            (0, "huevo", 1), (1, "bebé", 49), (49, "bebé", 1), (50, "joven", 200),
            (249, "joven", 1), (250, "adulta", 0), (5000, "adulta", 0),
        ]:
            with self.subTest(total=total):
                estado = estado_de(total)
                self.assertEqual((estado.etapa, estado.faltan), (etapa, faltan))
                self.assertTrue(0 <= estado.progreso <= 1)


class Dibujo(unittest.TestCase):
    def test_todas_las_etapas_y_animos_dan_un_svg_valido(self):
        for total in (0, 10, 100, 1000):
            for sin_comer in (0, 1, 2, 5, 20):
                with self.subTest(total=total, sin_comer=sin_comer):
                    dias = ultimos_dias(total, *[0] * sin_comer)
                    estado = calcular_estado(dias, CONFIG)
                    svg = dibujar(estado, dias, "Comi", frase(estado))
                    xml.dom.minidom.parseString(svg)

    def test_el_nombre_puede_llevar_cualquier_caracter(self):
        dias = ultimos_dias(1)
        svg = dibujar(calcular_estado(dias, CONFIG), dias, 'Pan & <"Tomate">', "Hola")
        xml.dom.minidom.parseString(svg)
        self.assertIn("Pan &amp; &lt;", svg)


if __name__ == "__main__":
    unittest.main()
