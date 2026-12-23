# Comi, la mascota que come commits

![Comi, de pie sobre mis contribuciones de GitHub](../tarjeta/mascota.svg)

Comi vive encima de mi gráfico de contribuciones de GitHub. Come cuando hago commits, crece con los meses y va perdiendo el color si la dejo sin comer. Una tarea de GitHub Actions la vuelve a dibujar cada 6 horas.

## Cómo es su vida

Un bocado es una contribución de las que GitHub pinta en verde: commits, pull requests, issues y revisiones de código. Su etapa depende de los bocados del último año.

| Huevo | Bebé, desde 1 bocado |
|---|---|
| ![Huevo](galeria/huevo.svg) | ![Bebé](galeria/bebe.svg) |

| Joven, desde 50 | Adulta, desde 250 |
|---|---|
| ![Joven](galeria/joven.svg) | ![Adulta](galeria/adulta.svg) |

Su ánimo depende de cuánto hace que no come:

| Hambrienta, a los 2 días | Triste, a los 4 |
|---|---|
| ![Hambrienta](galeria/hambrienta.svg) | ![Triste](galeria/triste.svg) |

A los 10 días se queda dormida y del todo gris, pero nunca se muere: el siguiente commit la despierta.

## Pruébala en tu PC

Descarga [comi.exe](https://github.com/aleeejannoo/mascota-de-commits/releases/latest/download/comi.exe) para Windows, ábrelo y escribe tu usuario de GitHub: tu mascota se abrirá en el navegador. No pide contraseña, porque mira tu gráfico público. Como el programa no está firmado, Windows puede avisar de que no lo reconoce; si te fías, pulsa **Más información** y después **Ejecutar de todas formas**.

## Adopta una

1. [Crea tu copia](https://github.com/aleeejannoo/mascota-de-commits/generate) con el nombre `mascota-de-commits` y déjala pública para que se vea en tu perfil. Mejor así que con un fork: GitHub no cuenta los commits de los forks y apaga sus tareas programadas.
2. Espera un minuto y recarga la página: tu mascota aparecerá dibujada al principio. Si no sale, entra en la pestaña **Actions**, abre **Dar de comer a la mascota** y pulsa **Run workflow**.
3. Pega esta línea en el [README de tu perfil](https://docs.github.com/es/account-and-profile/how-tos/profile-customization/managing-your-profile-readme) cambiando `TU_USUARIO`:

   ```md
   ![Mi mascota](https://raw.githubusercontent.com/TU_USUARIO/mascota-de-commits/tarjeta/mascota.svg)
   ```

## Hazla tuya

- **Nombre y ritmo de crecimiento:** en `config.json`.
- **Aspecto:** los archivos de `dibujos/` son texto y cada letra es un cuadradito de un color. Los colores están al principio de `dibujar.go`. Esta es la cabeza de la bebé:

  ```
  .......hh....
  ......hhh....
  ......h......
  ....#####....
  ..##--ooo##..
  ```

- **Carácter:** sus frases y los días que aguanta sin comer están en `mascota.go`. Si cambias esos días, cambia también los de `TestAnimo` en `mascota_test.go`.

Para probar tus cambios sin conexión, ejecuta `go run . --galeria` y abre `galeria/index.html`: verás todos los estados con datos inventados. Las pruebas se pasan con `go test`, y GitHub las repite cada vez que subes cambios. Solo hace falta [Go](https://go.dev/dl/) 1.26 o posterior.

Si publicas una versión en la sección **Releases** de tu copia, GitHub compila un `comi.exe` con tus cambios y se lo añade en un minuto o dos.

La tarea guarda la mascota con commits a tu nombre, pero en una rama aparte, `tarjeta`. GitHub no cuenta los de esa rama, así que tu mascota no puede alimentarse sola.

## Si no come

GitHub [solo cuenta un commit](https://docs.github.com/es/account-and-profile/how-tos/contribution-settings/troubleshooting-missing-contributions) si está en la rama principal, no es de un fork y lleva un correo que tengas en tu cuenta. Puede tardar hasta 24 horas en aparecer. Los de repositorios privados cuentan si [los muestras en tu perfil](https://docs.github.com/es/account-and-profile/how-tos/contribution-settings/manage-visibility-settings-for-private-contributions-and-achievements).

## Licencia

[MIT](LICENSE): puedes usarla, cambiarla y compartirla si mantienes el aviso de autor.
