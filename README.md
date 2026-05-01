# Curso de Go: de cero a intermedio/avanzado

Este material está pensado para autoestudio. Recorre Go desde los fundamentos hasta dos proyectos prácticos: una REST API y una CLI. Cada módulo incluye teoría, ejemplos ejecutables, ejercicios progresivos y soluciones separadas.

## Requisitos

- Go 1.22 o superior
- Consola con acceso al comando `go`
- Editor de texto o IDE con soporte para Go

## Cómo estudiar este curso

1. Lee el `README.md` del módulo para entender el concepto, el motivo detrás de él y los errores comunes.
2. Ejecuta primero los ejemplos de `examples/`.
3. Intenta resolver los ejercicios en `exercises/` sin mirar las soluciones.
4. Compara tu enfoque con `solutions/` y toma notas de estilo, legibilidad y manejo de errores.

## Estructura

```text
go-course/
  README.md
  go.mod
  01-fundamentals/
  02-control-flow/
  03-functions/
  04-arrays-slices-maps/
  05-structs-methods/
  06-interfaces/
  07-errors/
  08-packages-modules/
  09-concurrency/
  10-testing/
  11-rest-api-project/
  12-cli-project/
```

## Comandos útiles

Ejecuta estos comandos desde `go-course/`:

```bash
go run ./01-fundamentals/examples/basic
go run ./02-control-flow/examples/practical
go run ./09-concurrency/examples/practical
go test ./10-testing/...
go run ./11-rest-api-project/examples/practical/cmd/api
go run ./12-cli-project/examples/practical
go test ./...
```

## Ruta recomendada

1. `01-fundamentals`: sintaxis mínima, tipos y ejecución de programas.
2. `02-control-flow`: decisiones, ciclos y control de iteraciones.
3. `03-functions`: composición de lógica y reutilización.
4. `04-arrays-slices-maps`: trabajo con colecciones.
5. `05-structs-methods`: modelado de dominio.
6. `06-interfaces`: desacoplar comportamiento.
7. `07-errors`: manejo explícito de errores.
8. `08-packages-modules`: organización real de proyectos.
9. `09-concurrency`: goroutines, canales y sincronización.
10. `10-testing`: pruebas, benchmarks y mocks básicos.
11. `11-rest-api-project`: API HTTP con estructura limpia.
12. `12-cli-project`: herramienta de línea de comandos útil y mantenible.

## Sugerencia de ritmo

- 3 a 5 sesiones por semana
- 60 a 90 minutos por sesión
- 1 módulo por semana hasta concurrencia
- 1 semana adicional para testing y cada proyecto

## Convenciones del curso

- El código busca ser idiomático y simple.
- Los ejemplos usan escenarios realistas: usuarios, productos, pedidos, workers y APIs.
- Las soluciones priorizan claridad antes que microoptimizaciones.
- Los ejercicios dejan espacio para que tomes decisiones de diseño, pero las soluciones muestran una referencia sólida.

## Next steps

Cuando termines este curso, una progresión natural es profundizar en:

- Gin y Fiber para construir APIs más rápido.
- PostgreSQL y diseño de repositorios.
- Docker para empaquetar servicios.
- Clean Architecture y separación de capas.
- gRPC para comunicación eficiente entre servicios.
- Observabilidad: logs, métricas y tracing.
- Performance: profiling, benchmarking y reducción de allocations.
