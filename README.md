# Kaoru Video · Video Studio

Reproductor local de MP4 para Windows x64. Interfaz en español, estética violeta y el icono proporcionado por el usuario.

## Uso

1. Abre `KaoruVideo.exe` (Windows 10/11 x64). No requiere instalar Go, Node, FFmpeg ni Python. Utiliza Microsoft Edge instalado en Windows en modo aplicación; si no encuentra Edge, abre el navegador predeterminado. No necesita Internet para operar.
2. Importa o arrastra un MP4. Kaoru guarda una copia local para tenerla disponible al volver a abrir la app.
3. Introduce horas, minutos, segundos y milisegundos opcionales. Por ejemplo: 0 h, 0 min, 12 s, 345 ms = `00:00:12.345`. Pulsa **Ir al tiempo**. La caja de segundos acepta también segundos acumulados (90 s = 1 min 30 s).
4. Usa el selector de velocidad de 0.01× a 2×. Las velocidades por debajo de 0.25× son reproducción simulada mediante pequeños saltos, sin audio. Los botones de paso estiman el intervalo según los FPS indicados.
5. Pulsa **Fotograma completo** para guardar una captura PNG a la resolución decodificada original. Para recortar, pulsa **Seleccionar región**, arrastra, mueve la selección o ajusta sus esquinas y pulsa **Guardar recorte**. El recorte usa las coordenadas de los píxeles del video, no las de la pantalla.
6. Crea un bookmark en el instante actual. Puedes personalizar el color de tarjeta y texto, tamaño, fuente instalada, título y nota. El módulo **Bookmarks** permite buscar, filtrar, editar, eliminar, regresar al tiempo, guardar su PNG o exportar un ZIP con PNG y metadatos JSON. El ZIP no incluye los videos.
7. En **Configuración** elige la carpeta de salida. Por defecto se usa `Downloads` dentro de tu perfil de usuario; puedes cambiarla si Windows redirige Descargas a otra carpeta.

## Datos y límites

- Los MP4 y miniaturas se copian a `%APPDATA%\KaoruVideo` (o al directorio de configuración que Windows informe). Renombrar/eliminar dentro de la biblioteca no modifica el archivo original. Eliminar un video elimina sus bookmarks asociados. Conserva respaldos si necesitas los datos.
- Las capturas se guardan como PNG sin pérdida de compresión ni reescalado; la calidad se limita a la imagen decodificada, a la resolución y códec originales. No se inventan fotogramas entre los tiempos disponibles. El timestamp solicitado tiene precisión de milisegundos, pero el fotograma visible depende del FPS, los timestamps y el motor del navegador. Los pasos de FPS son aproximados, especialmente para videos de tasa variable. El indicador de fotograma muestra el timestamp informado por el motor cuando está disponible.
- El códec MP4 debe ser compatible con Edge (H.264/AAC recomendado). No es un transcodificador ni admite archivos protegidos por DRM. La captura de fotograma completo no incluye bordes ni controles del reproductor.
- La aplicación inicia un servidor de uso local en `127.0.0.1` con un puerto dinámico y token de sesión aleatorio. No sube archivos a un servicio remoto. Edge utiliza un perfil separado. El proceso se cierra con **Salir de Kaoru** o después de un periodo sin actividad del cliente. Solo se permite una instancia Windows.
- El binario no está firmado digitalmente. Windows puede mostrar SmartScreen; revisa el código y compila desde el repositorio si prefieres verificarlo por ti mismo.

## Compilar el ejecutable

Instala Go 1.23 o superior desde https://go.dev/dl/. En PowerShell, en la raíz:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\build.ps1
```

Resultado: `dist\KaoruVideo.exe`. No hace falta regenerar el icono: `icon_windows_amd64.syso` ya está versionado. Para regenerarlo si cambias el ICO: `python scripts/make_resource.py`.

## Pruebas

```powershell
go test -v ./...
```

El test verifica rutas, importación, streaming por rangos de bytes, renombrado, persistencia, PNG (incluido no sobrescribir), bookmarks con miniatura y estilo, exportación y borrado. Se compiló el binario PE x64 y se verificaron sus recursos de icono. Los scripts JavaScript pasaron comprobación de sintaxis con Node. La prueba interactiva `tests/smoke.py` quedó pendiente: Chromium en el entorno de compilación bloqueó el acceso al sitio local por una política administrativa. No se ejecutó el EXE en Windows. El workflow de GitHub Actions compila el EXE y ejecuta las pruebas en Windows.

## Publicar en GitHub

El ZIP de código contiene `.git` y el historial de commits creado durante el desarrollo. No ejecutes `git init` ni vuelvas a crear los commits.

Con GitHub CLI (`gh`), autenticado como `cmezav`:

```powershell
git log --oneline
gh auth login
gh repo create cmezav/kaoru-video --private --source=. --remote=origin --push
```

Si ya creaste un repositorio vacío:

```powershell
git remote add origin https://github.com/cmezav/kaoru-video.git
git push -u origin main
```

Cambia `--private` por `--public` si quieres publicar el código y el icono, siempre que tengas permiso para distribuir la imagen. Los commits de desarrollo están atribuidos a `Kaoru Video`, no a la cuenta personal del usuario. El proyecto no se ha publicado automáticamente.
