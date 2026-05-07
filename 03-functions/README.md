# 03. Funciones

## Qué es

Las funciones agrupan comportamiento reutilizable. Son la unidad básica para dividir reglas de negocio, validaciones y transformaciones de datos.

## Por qué existe

Sin funciones, `main` crecería demasiado rápido. Las funciones permiten dar nombres al comportamiento, probarlo mejor y reutilizarlo sin copiar y pegar código.

## Cuándo usarlo

Úsalas cuando una pieza de lógica tenga una responsabilidad clara: calcular totales, validar inputs, mapear datos o coordinar un flujo pequeño.

## Qué vas a aprender aquí

En este módulo vas a practicar la forma idiomática de declarar y usar funciones en Go:

- parámetros tipados
- valores de retorno
- retornos múltiples
- funciones anónimas
- closures que capturan estado

## Sintaxis clave

```go
func subtotal(price float64, quantity int) float64 {
	return price * float64(quantity)
}

func splitEmail(email string) (string, string) {
	parts := strings.Split(email, "@")
	return parts[0], parts[1]
}
```

Qué debes notar:

- El tipo va después del nombre del parámetro.
- El tipo de retorno va después de los parámetros.
- Una función puede devolver más de un valor.
- La conversión `float64(quantity)` es explícita; Go no convierte tipos numéricos automáticamente.

## Funciones anónimas y closures

```go
normalize := func(name string) string {
	return strings.TrimSpace(strings.ToLower(name))
}

func nextTicketGenerator() func() int {
	next := 1

	return func() int {
		id := next
		next++
		return id
	}
}
```

Ideas importantes:

- Una función anónima puede guardarse en una variable.
- Una closure recuerda variables de su entorno, como `next`.
- Esto sirve para factories pequeñas, contadores o configuración localizada.

## Buenas prácticas

- Haz funciones pequeñas y con un solo propósito.
- Prefiere parámetros explícitos antes que depender de estado global.
- Devuelve múltiples valores cuando el resultado lo pida, por ejemplo dato + error.
- Usa funciones anónimas cuando la lógica solo viva cerca de donde se usa.

## Errores comunes

- Crear funciones gigantes con varias responsabilidades.
- Elegir nombres genéricos como `process` o `handleData`.
- Forzar closures cuando una función normal es más clara.
- Ignorar el segundo valor de retorno cuando representa un error o estado importante.

## Conceptos del módulo

### Parámetros y `return`

Los parámetros hacen explícitas las entradas. `return` deja claro qué produce la función.

### Múltiples valores de retorno

Go los usa mucho para devolver resultado y error, o resultado y metadatos asociados.

### Funciones anónimas

Son funciones sin nombre que puedes asignar a variables o invocar inmediatamente.

### Closures

Una closure captura variables del entorno. Son útiles para contadores, factories y pequeñas configuraciones de comportamiento.

## Ejemplos

- `examples/basic`: funciones puras, retornos múltiples y una closure para IDs.
- `examples/practical`: cálculo y validación simple de un checkout.

## Ejercicios

1. Crear una función que calcule descuento.
2. Devolver nombre y dominio de un email.
3. Usar una función anónima para normalizar nombres de productos.
4. Crear una closure que genere números de ticket.
5. Encadenar varias funciones para preparar un pedido.

## Comandos del módulo

```bash
go run ./03-functions/examples/basic
go run ./03-functions/examples/practical
go run ./03-functions/solutions/exercise-05
```
