# Comi, la mascota que come commits

![Comi, de pie sobre mis contribuciones de GitHub](../tarjeta/mascota.svg)

Comi vive encima de mi gráfico de contribuciones de GitHub. Come cuando hago commits, crece con los meses y va perdiendo el color si la dejo sin comer. Una tarea de GitHub Actions la vuelve a dibujar cada 6 horas.

## Cómo es su vida

Un bocado es una contribución de las que GitHub pinta en verde: commits, pull requests, issues y revisiones de código. Su etapa depende de los bocados del último año:

![Huevo al empezar, bebé desde 1 bocado, joven desde 50 y adulta desde 250](galeria/etapas.svg)

Su ánimo depende de cuánto hace que no come, y el cielo cambia con él:

![Contenta si come a diario, hambrienta a los 2 días, triste a los 4 y dormida a los 10](galeria/animos.svg)

Dormida se queda del todo gris, pero nunca se muere: el siguiente commit la despierta.

El suelo que pisa son mis últimos meses de contribuciones: cada cuadradito es un día, más verde cuanto más hice, y los mejores días dan flor. Del 15 de diciembre al 6 de enero lleva gorro de Navidad.

## Pruébala en tu PC

Descarga [comi.exe](https://github.com/aleeejannoo/mascota-de-commits/releases/latest/download/comi.exe) para Windows y ábrelo: en tu navegador saldrá una página donde escribir un usuario de GitHub, el tuyo o el de cualquiera, para ver a su mascota y guardarla como imagen. No pide contraseña, porque mira el gráfico público. Como el programa no está firmado, Windows puede avisar de que no lo reconoce; si te fías, pulsa **Más información** y después **Ejecutar de todas formas**.

## Adopta una

1. [Crea tu copia](https://github.com/aleeejannoo/mascota-de-commits/generate) con el nombre `mascota-de-commits` y déjala pública para que se vea en tu perfil. Mejor así que con un fork: GitHub no cuenta los commits de los forks y apaga sus tareas programadas.
2. Espera un minuto y recarga la página: tu mascota aparecerá dibujada al principio. Si no sale, entra en la pestaña **Actions**, abre **Dar de comer a la mascota** y pulsa **Run workflow**.
3. Pega esta línea en el [README de tu perfil](https://docs.github.com/es/account-and-profile/how-tos/profile-customization/managing-your-profile-readme) cambiando `TU_USUARIO`:

   ```md
   ![Mi mascota](https://raw.githubusercontent.com/TU_USUARIO/mascota-de-commits/tarjeta/mascota.svg)
   ```

## Hazla tuya

- **Nombre y ritmo de crecimiento:** en `config.json`.
- **Aspecto:** los archivos de `dibujos/` son texto y cada letra es un cuadradito de un color. Los colores están al principio de `dibujar.go`, y el cielo y el suelo, en `paisaje.go`. Esta es la cabeza de la bebé:

  ```
  .......hh....
  ......hhh....
  ......h......
  ....#####....
  ..##--ooo##..
  ```

- **Carácter:** sus frases y los días que aguanta sin comer están en `mascota.go`. En el bocadillo caben cuatro líneas de unas 19 letras.
- **Gorro:** las fechas en que lo lleva están en la función `llevaGorro` de `dibujar.go`.
- **`comi.exe`:** su página está en `pagina.html` y su icono es la bebé, tal como la dibujes. Para verlos, ejecuta `go run .`.

Si cambias los días que aguanta sin comer o las fechas del gorro, cambia también `TestAnimo` o `TestGorro` en `mascota_test.go`.

Para probar tus cambios sin conexión, ejecuta `go run . --galeria` y abre `galeria/index.html`: verás todos los estados con datos inventados. Así también se actualizan las dos imágenes de este README. Las pruebas se pasan con `go test`, y GitHub las repite cada vez que subes cambios. Solo hace falta [Go](https://go.dev/dl/) 1.26 o posterior.

Si publicas una versión en la sección **Releases** de tu copia, GitHub compila un `comi.exe` con tus cambios y se lo añade en unos minutos.

La tarea guarda la mascota con commits a tu nombre, pero en una rama aparte, `tarjeta`. GitHub no cuenta los de esa rama, así que tu mascota no puede alimentarse sola.

## Si no come

GitHub [solo cuenta un commit](https://docs.github.com/es/account-and-profile/how-tos/contribution-settings/troubleshooting-missing-contributions) si está en la rama principal, no es de un fork y lleva un correo que tengas en tu cuenta. Puede tardar hasta 24 horas en aparecer. Los de repositorios privados cuentan si [los muestras en tu perfil](https://docs.github.com/es/account-and-profile/how-tos/contribution-settings/manage-visibility-settings-for-private-contributions-and-achievements).

## Licencia

[MIT](LICENSE): puedes usarla, cambiarla y compartirla si mantienes el aviso de autor.
