# 02. Control de flujo

## Qué es

El control de flujo define cómo decide y repite trabajo un programa. En Go gira alrededor de `if`, `switch`, `for`, `break` y `continue`.

## Por qué existe

Todo programa backend necesita validar entradas, decidir rutas, iterar colecciones y cortar trabajo cuando detecta errores o condiciones especiales.

## Cuándo usarlo

Lo usarás al validar requests, procesar pedidos, aplicar reglas de negocio, construir retries y recorrer datos.

## Buenas prácticas

- Usa condiciones simples y expresivas.
- Prefiere `switch` cuando comparas varios estados del mismo valor.
- Usa `continue` para descartar casos temprano y reducir indentación.
- Usa `break` cuando realmente quieras cortar el loop por una condición importante.

## Errores comunes

- Anidar demasiados `if`.
- Hacer bucles infinitos sin una salida clara.
- Usar `switch` para lógica que se entiende mejor con funciones.
- Olvidar que Go solo tiene `for`, no `while`.

## Conceptos del módulo

### `if` y `else`

Sirven para tomar decisiones binarias o encadenadas. Son ideales para validaciones de entrada y guard clauses.

### `switch`

Hace más legible el código cuando hay varios casos posibles, por ejemplo estados de un pedido o niveles de prioridad.

### `for`

Es el único bucle de Go. Puede comportarse como `while`, loop clásico con contador o `range` sobre colecciones.

### `break` y `continue`

- `break` termina el loop actual.
- `continue` salta a la siguiente iteración.

## Ejemplos

- `examples/basic`: valida un pedido con `if`, `switch` y un loop simple.
- `examples/practical`: procesa una cola de pedidos descartando algunos y frenando al encontrar un estado crítico.

## Ejercicios

1. Validar si un usuario puede acceder a un panel.
2. Clasificar prioridad de envío con `switch`.
3. Sumar pedidos procesables con `for`.
4. Saltar pedidos inválidos con `continue`.
5. Simular reintentos con corte anticipado usando `break`.

## Comandos del módulo

```bash
go run ./02-control-flow/examples/basic
go run ./02-control-flow/examples/practical
go run ./02-control-flow/solutions/exercise-05
```
