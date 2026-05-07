# 02. Control de flujo

## Qué es

El control de flujo define cómo decide y repite trabajo un programa. En Go gira alrededor de `if`, `switch`, `for`, `break` y `continue`.

## Por qué existe

Todo programa backend necesita validar entradas, decidir rutas, iterar colecciones y cortar trabajo cuando detecta errores o condiciones especiales.

## Cuándo usarlo

Lo usarás al validar requests, procesar pedidos, aplicar reglas de negocio, construir retries y recorrer datos.

## Qué vas a aprender aquí

En este módulo vas a ver cómo se escribe la lógica condicional e iterativa en Go:

- decisiones con `if` y `else`
- selección por casos con `switch`
- bucles con `for`
- recorridos con `range`
- cortes de flujo con `break` y `continue`

## Sintaxis clave

```go
if total > 100 {
	fmt.Println("envío gratis")
} else {
	fmt.Println("envío estándar")
}

if stock, ok := inventory["sku-1"]; ok && stock > 0 {
	fmt.Println("disponible")
}
```

Qué debes notar:

- Go no usa paréntesis en la condición.
- Puedes declarar variables dentro del `if`.
- Las llaves son obligatorias, aunque el bloque tenga una sola línea.

## `switch` y `for`

```go
switch status {
case "pending":
	fmt.Println("esperando pago")
case "paid", "confirmed":
	fmt.Println("listo para preparar")
default:
	fmt.Println("estado desconocido")
}

for i := 0; i < 3; i++ {
	fmt.Println(i)
}

for _, orderID := range []string{"A-1", "A-2", "A-3"} {
	fmt.Println(orderID)
}
```

Ideas importantes:

- `switch` en Go suele ser más limpio que muchos `if` encadenados.
- Go solo tiene `for`; con él modelas `while`, contador y recorridos con `range`.
- Si no necesitas una variable de `range`, usa `_`.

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

Es el único bucle de Go. Puede comportarse como loop clásico con contador, como `while` o como `range` sobre colecciones.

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
