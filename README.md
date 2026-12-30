<p align="center">
  <img src="assets/logo.png" width="118" alt="Icono de Seanime Translator">
</p>
<h1 align="center">Seanime Translator</h1>
<p align="center">Traduce los subtítulos de tus animes al español latino sin salir del reproductor de Seanime.</p>
<p align="center">
  <a href="LICENSE"><img alt="Licencia MIT" src="https://img.shields.io/badge/licencia-MIT-7657ca"></a>
  <img alt="Versión 1.6" src="https://img.shields.io/badge/versión-1.6-8064db">
  <img alt="Windows x64" src="https://img.shields.io/badge/Windows-x64-3578ba">
  <img alt="Portable" src="https://img.shields.io/badge/portable-sin_instalador-237b65">
  <img alt="Go 1.24.4" src="https://img.shields.io/badge/Go-1.24.4-167c96">
</p>
<p align="center">
  <strong><a href="https://github.com/Amanefeynris/Seanime-Translator/raw/refs/heads/main/downloads/SeanimeTranslator-1.6-Portable.zip">Descargar para Windows x64</a></strong> ·
  <a href="#primeros-pasos">Primeros pasos</a> ·
  <a href="#ajustes">Ajustes</a> ·
  <a href="#preguntas-frecuentes">Preguntas frecuentes</a>
</p>

## ¿Para qué sirve?

Encontraste el episodio que querías ver, pero solo trae subtítulos en inglés. Selecciona esa pista en [Seanime](https://seanime.app/) y deja que Seanime Translator traduzca el texto con Gemini. El reproductor conserva los tiempos de la pista original.

El traductor funciona en segundo plano y guarda las traducciones en tu PC para reutilizarlas al repetir un episodio. Necesitas una pista de subtítulos de texto. La aplicación no transcribe el audio ni lee subtítulos incrustados en la imagen.

## Primeros pasos

Necesitas Windows de 64 bits, el reproductor integrado de Seanime con la opción **OpenAI Compatible** y una clave de Gemini. Para traducir texto nuevo, necesitas conexión a internet.

### 1. Abre el traductor

[Descarga el ZIP portátil](https://github.com/Amanefeynris/Seanime-Translator/raw/refs/heads/main/downloads/SeanimeTranslator-1.6-Portable.zip), extráelo en una carpeta que quieras conservar y abre **SeanimeTranslator.exe**. Si GitHub muestra la ficha del archivo, pulsa **Download raw file**. El ejecutable viene sin firma digital.

### 2. Conecta Gemini

1. Pulsa **Obtener clave en Google AI Studio** o abre [la página de claves](https://aistudio.google.com/apikey).
2. Inicia sesión, crea una clave en tu proyecto de Google y cópiala.
3. En la pestaña **Conexión** del traductor, pégala en **Clave de Gemini** y pulsa **Aplicar y probar** una vez.
4. Espera el mensaje **Gemini respondió correctamente**. La prueba envía una frase corta y cuenta como una llamada.

> [!IMPORTANT]
> **La clave de Google va únicamente en Seanime Translator.** Deja vacío el campo **API Key** del reproductor de Seanime.

### 3. Configura Seanime

Abre un episodio y entra en **Preferences → Translation**. En la ventana del traductor puedes hacer clic en las filas **Base URL** y **Model** para copiar sus valores.

| Campo en Seanime | Valor |
| --- | --- |
| Enable Translation | Activado |
| Provider | `OpenAI Compatible` |
| Target Language | `Spanish` |
| Base URL | `http://127.0.0.1:5678/v1` |
| Model | `anime-translator` |
| API Key (optional) | **Dejar vacío** |

Pulsa **Save**, cierra el episodio y vuelve a abrirlo. Selecciona la pista de texto en inglés. La primera traducción puede tardar mientras se procesan los diálogos.

> [!TIP]
> Si el episodio ya incluye español, desactiva **Enable Translation** y elige esa pista para ahorrar cuota.

## Ajustes

| Opción | Qué hace |
| --- | --- |
| **Recordar clave** | Guarda la clave aplicada con el cifrado de tu usuario de Windows. Desmarca la opción para eliminar la copia guardada. |
| **Iniciar con Windows** | Abre la aplicación al iniciar sesión. Si la cambias de carpeta, desactiva esta opción antes de moverla y vuelve a activarla después. |
| **Abrir en la bandeja** | Inicia la aplicación junto al reloj cuando ya hay una clave disponible. |
| **Solo caché** | Bloquea nuevas llamadas a Gemini durante la sesión, incluida la prueba de clave. Si falta texto, la pista puede quedar incompleta o no aparecer. |
| **Limpiar caché** | Pide confirmación y borra las traducciones locales, incluidas las de versiones anteriores. |

La **X** oculta la ventana. Para volver a abrirla, haz clic en el icono junto al reloj. Para cerrar el programa por completo, haz clic derecho y elige **Salir**.

## Preguntas frecuentes

<details>
<summary><strong>¿Cómo compruebo que funciona la caché?</strong></summary>

Traduce un episodio completo con la versión 1.6. Sal del traductor y ábrelo otra vez. Activa **Solo caché** antes de volver a reproducir el episodio. Si Seanime vuelve a solicitar el texto, el contador de líneas reutilizadas debería subir sin aumentar las llamadas a Gemini.

La versión 1.6 busca primero el bloque exacto, después las frases vecinas y por último la línea aislada. Una frase ambigua puede recuperar una traducción de otro contexto. Los bloques antiguos de la 1.5 se aprovechan cuando coinciden con el original.

</details>

<details>
<summary><strong>¿Por qué sigo viendo los subtítulos en inglés?</strong></summary>

Comprueba que el traductor esté abierto en el mismo equipo que el servidor de Seanime. Si **Solicitudes** sigue en cero, revisa la URL, activa la traducción y vuelve a abrir el episodio. Si el contador sube, revisa el mensaje debajo de la clave y desactiva **Solo caché** si es la primera vez que ves el capítulo.

</details>

<details>
<summary><strong>¿Qué significan los contadores y el error 429?</strong></summary>

**Solicitudes** cuenta las peticiones de Seanime. **Llamadas a Gemini** incluye pruebas y reintentos. **Líneas en caché** cuenta las líneas reutilizadas durante la sesión. Una sola llamada puede traducir texto de varias solicitudes.

El error 429 indica que Gemini ha limitado las solicitudes. Consulta [los límites de tu proyecto](https://aistudio.google.com/rate-limit) antes de reintentar. El contador diario de Ajustes solo estima los intentos de esta aplicación y cambia de día según la hora del Pacífico. El consumo y el costo dependen de tu proyecto de Google.

</details>

<details>
<summary><strong>¿Qué hago si el puerto 5678 está ocupado?</strong></summary>

Busca el icono del traductor junto al reloj. Si ya está abierto, usa esa instancia. Para actualizar, elige **Salir** antes de ejecutar la nueva versión.

</details>

## Datos y privacidad

- El traductor envía a Gemini el texto pendiente de traducir. El audio y el video permanecen fuera de esas solicitudes.
- Las traducciones se guardan sin cifrar en `%LOCALAPPDATA%\SeanimeTranslator\es-v2`. La clave guardada se protege por separado mediante Windows DPAPI.
- El servidor escucha en `127.0.0.1:5678` sin autenticación. Otros programas del mismo equipo podrían consumir cuota mientras esté activo.
- Si compartes una captura para reportar un problema, oculta tu clave y cualquier dato personal.

## Para desarrolladores

<details>
<summary><strong>Compilar y ejecutar las pruebas en Windows x64</strong></summary>

Con Go 1.24.4 y desde la raíz del repositorio, ejecuta en PowerShell

```powershell
cd src
go test -v .
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o ../SeanimeTranslator.exe .
```

El recurso de Windows con el icono ya está incluido. Las pruebas utilizan respuestas simuladas. Para probar el reproductor real, sigue la guía de configuración.

La aplicación usa `gemini-3.1-flash-lite`, agrupa hasta 64 líneas por llamada y separa los intentos al menos 4,5 segundos durante la sesión. El valor `anime-translator` es el nombre que se configura en Seanime.

</details>

## Licencia

El proyecto se distribuye bajo la [licencia MIT](LICENSE). Consulta los [avisos y licencias de terceros](Licencias.txt).

---

<p align="center">Proyecto independiente de la comunidad. Sin afiliación oficial con Seanime ni Google.</p>
