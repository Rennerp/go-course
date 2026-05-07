# 01. Fundamentos de Go

## Qué es

Go es un lenguaje compilado, estático y fácil de leer. Su punto fuerte es ayudarte a construir herramientas, APIs y servicios sin una sintaxis pesada ni demasiada magia.

## Por qué existe

Go nació para resolver problemas frecuentes en sistemas backend: compilaciones lentas, herramientas inconsistentes y código difícil de mantener en equipos grandes.

## Cuándo usarlo

Úsalo cuando quieras construir CLIs, APIs, workers, herramientas internas o servicios de red con buen rendimiento y bajo coste de mantenimiento.

## Qué vas a aprender aquí

En este módulo vas a reconocer la forma básica de un programa en Go:

- cómo se declara un paquete
- cómo empieza la ejecución en `main`
- cómo declarar variables y constantes
- cómo funciona la inferencia de tipos
- cuáles son los tipos básicos y sus zero values

## Sintaxis clave

```go
package main

import "fmt"

func main() {
	const appName = "shop-api"

	var port int = 8080
	debug := true
	owner := "Mila"

	fmt.Println(appName, port, debug, owner)
}
```

Qué debes notar:

- `package main` define un programa ejecutable.
- `import "fmt"` trae un paquete de la librería estándar.
- `func main()` es el punto de entrada.
- `const` se usa para valores que no cambian.
- `var port int = 8080` declara variable con tipo explícito.
- `owner := "Mila"` usa inferencia de tipos dentro de una función.

## Tipos básicos y zero values

```go
var name string
var age int
var price float64
var active bool

fmt.Println(name, age, price, active)
```

Si no inicializas una variable, Go le asigna un zero value seguro:

- `string` -> `""`
- `int` -> `0`
- `float64` -> `0`
- `bool` -> `false`

## Buenas prácticas

- Empieza con programas pequeños y ejecutables.
- Usa nombres claros y cortos.
- Aprovecha la inferencia de tipos cuando el valor ya deja claro el tipo.
- Declara constantes para valores que no cambian.
- Mantén `main` pequeño y fácil de leer.

## Errores comunes

- Mezclar `:=` con redeclaraciones innecesarias.
- Usar `var` en todas partes aunque la inferencia sea más clara.
- No entender los zero values y asumir que una variable ya viene con datos útiles.
- Poner demasiada lógica dentro de `main`.

## Conceptos del módulo

### `go mod`

`go mod` administra dependencias y define la identidad del proyecto. Un proyecto moderno en Go empieza con un archivo `go.mod`.

### `package main`

Todo programa ejecutable arranca en un paquete llamado `main`. Si el paquete no se llama así, Go lo trata como una librería.

### `func main`

La función `main()` es el punto de entrada del programa. Cuando ejecutas `go run`, Go compila el paquete y luego invoca esa función.

### `fmt.Println`

Es la forma más simple de escribir texto en consola. Te sirve para aprender, depurar y construir CLIs sencillas.

### Cómo ejecutar programas

- `go run ./01-fundamentals/examples/basic`
- `go run ./01-fundamentals/examples/practical`
- `go build ./01-fundamentals/examples/basic`

## Ejemplos

- `examples/basic`: muestra `package main`, `func main`, tipos básicos, constantes e inferencia.
- `examples/practical`: arma un resumen simple de un pedido como si fuera el arranque de una API de e-commerce.

## Ejercicios

1. Saludo de usuario: arma un mensaje con nombre, rol y estado activo.
2. Resumen de producto: calcula subtotal e IVA a partir de precio y cantidad.
3. Configuración mínima: imprime zero values de una configuración de servicio.
4. Estado de cuenta: combina `const`, `bool` y `float64`.
5. Checkout simple: muestra un resumen completo de compra con datos tipados.

## Comandos del módulo

```bash
go run ./01-fundamentals/examples/basic
go run ./01-fundamentals/examples/practical
go run ./01-fundamentals/exercises/exercise-01
go run ./01-fundamentals/solutions/exercise-05
```
