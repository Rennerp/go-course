# 04. Arrays, slices y maps

## Qué es

Estas estructuras permiten manejar colecciones. En Go, los arrays tienen tamaño fijo, los slices son vistas dinámicas sobre arrays y los maps guardan pares clave-valor.

## Por qué existe

En backend casi todo se procesa en lotes o colecciones: usuarios, productos, IDs, métricas o resultados intermedios.

## Cuándo usarlo

- Arrays: cuando el tamaño es fijo y parte del significado del dato.
- Slices: cuando necesitas una lista flexible.
- Maps: cuando buscas acceso rápido por clave.

## Buenas prácticas

- Prefiere slices en la mayoría de casos.
- Usa `append` en vez de gestionar memoria manualmente.
- Revisa `len` y `cap` para entender crecimiento.
- Comprueba si una clave existe en un map cuando ese detalle importe.

## Errores comunes

- Suponer que un array y un slice son lo mismo.
- Modificar un slice sin pensar en la capacidad compartida.
- Acceder a claves inexistentes en un map sin distinguir zero value de dato real.
- Elegir map cuando el orden importa.

## Conceptos del módulo

### Arrays

Tienen tamaño fijo y su tamaño forma parte del tipo, por ejemplo `[3]int`.

### Slices

Son la estructura más usada para listas. Soportan `append`, `len`, `cap` e iteración con `range`.

### Maps

Sirven para búsquedas rápidas por clave, como productos por SKU o usuarios por ID.

### Iteración

`for range` recorre arrays, slices y maps de forma clara y muy idiomática.

## Ejemplos

- `examples/basic`: diferencias entre array, slice y map.
- `examples/practical`: agrega cantidades por producto a partir de pedidos.

## Ejercicios

1. Recorrer un array de ventas semanales.
2. Construir un slice de pedidos recientes.
3. Contar categorías con un map.
4. Filtrar usuarios únicos desde un slice.
5. Generar un resumen de stock por SKU.

## Comandos del módulo

```bash
go run ./04-arrays-slices-maps/examples/basic
go run ./04-arrays-slices-maps/examples/practical
go run ./04-arrays-slices-maps/solutions/exercise-05
```
