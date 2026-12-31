# Loglens

[![CI](https://github.com/trobukan/loglens/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/trobukan/loglens/actions/workflows/ci.yml)

¿Qué rutas acumulan más errores HTTP? Loglens lee registros JSONL línea por línea,
cuenta las respuestas por código de estado y muestra hasta cinco rutas con más
respuestas 4xx y 5xx.

![Demo de Loglens: 100 solicitudes válidas, una línea inválida y siete errores en /orders](docs/demo.png)

## Usar un binario

Cuando haya una [versión publicada](https://github.com/trobukan/loglens/releases),
descarga `checksums.txt` y el paquete de tu sistema: `linux` o `darwin` (macOS)
en `.tar.gz`, o `windows` en `.zip`. Elige `amd64` para x86-64 o `arm64` para
ARM de 64 bits, incluido Apple Silicon.

Antes de descomprimir, compara el SHA-256 del paquete con su entrada en
`checksums.txt`. Usa `sha256sum` en Linux, `shasum -a 256` en macOS o
`Get-FileHash -Algorithm SHA256` en PowerShell, seguido del nombre del archivo.

Desde la carpeta extraída, ejecuta `./loglens testdata/access.jsonl`
o `.\loglens.exe testdata\access.jsonl` en PowerShell.

## Compilar y probar la demo

Necesitas Git y Go 1.27.5 o posterior.

```sh
git clone https://github.com/trobukan/loglens.git
cd loglens
go build -o loglens .
./loglens < testdata/access.jsonl
```

El archivo incluye una línea dañada entre 100 solicitudes válidas. Loglens la
cuenta y continúa leyendo. El informe muestra 72 respuestas con código 200,
12 con 404 y 16 con 500.

## Analizar tus registros

Cada línea debe contener un objeto JSON con `path` (texto no vacío) y `status`
(entero entre 100 y 599). Los campos adicionales se ignoran.

```jsonl
{"path":"/orders","status":500}
{"path":"/login","status":200}
{"path":"/orders","status":404}
```

Puedes pasar la ruta del archivo o enviar los registros por la entrada estándar:

```sh
./loglens access.jsonl
printf '%s\n' '{"path":"/orders","status":500}' | ./loglens
```

## Cómo interpretar el informe

- Las rutas se ordenan por cantidad de errores, no por porcentaje de solicitudes fallidas. Los empates se resuelven por orden alfabético.
- Loglens agrupa por el valor exacto de `path`. Por ejemplo, `/orders` y `/orders?id=1` se cuentan por separado. Si las consultas contienen datos sensibles, elimínalos antes de compartir el informe.
- La memoria crece con la cantidad de rutas distintas con errores. Cada línea debe ocupar menos de 1 MiB; superar el límite del lector interrumpe el análisis.

## Verificación local

```sh
go vet ./...
go test -race ./...
go build ./...
```

## Preparar una versión

Con GoReleaser v2.20.7, ejecuta `goreleaser check` y
`goreleaser release --snapshot --clean` para regenerar `dist/` sin publicar.
Al subir un tag estable con formato `vX.Y.Z`, GitHub Actions ejecuta las
pruebas y publica los seis paquetes, `checksums.txt` y las notas de GitHub.
