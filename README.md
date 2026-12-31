# Loglens

Analiza registros HTTP línea por línea y muestra las cinco rutas con más errores.

Con Go 1.27.5, desde la raíz del proyecto:

```sh
go build -o loglens .
./loglens < testdata/access.jsonl
./loglens testdata/access.jsonl
```

Ambos comandos deben mostrar 100 solicitudes válidas y una línea inválida.
La ruta con más errores es `/orders`, con 7. Ejecuta `go test ./...` para comprobar el informe completo.

Cada línea debe contener un objeto JSON como `{"path":"/orders","status":500}`.
`path` debe contener texto y `status` debe ser un entero de 100 a 599.
Las líneas inválidas se cuentan y se omiten. Los errores incluyen 4xx y 5xx.
Los empates se ordenan por ruta y se usa el valor exacto de `path`, incluidos los parámetros de consulta.

La memoria crece con la cantidad de rutas distintas con errores. Cada línea debe ocupar
menos de 1 MiB; superar el límite del lector interrumpe el análisis.
