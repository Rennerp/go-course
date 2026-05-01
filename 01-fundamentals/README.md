# 01. Fundamentos de Go

## Qué es

Go es un lenguaje compilado, estático y sencillo de leer. Su punto fuerte es permitir que equipos backend construyan herramientas, APIs y servicios concurrentes sin una curva sintáctica innecesaria.

## Por qué existe

Go nació para resolver problemas muy comunes en sistemas backend: tiempos de compilación lentos, complejidad accidental, herramientas inconsistentes y dificultad para mantener servicios concurrentes grandes.

## Cuándo usarlo

Usa Go cuando quieras construir CLIs, APIs, workers, herramientas internas, procesamiento de datos o servicios de red con buen rendimiento y bajo coste de mantenimiento.

## Buenas prácticas

- Empieza con programas pequeños y ejecutables.
- Usa nombres claros y cortos.
- Aprovecha la inferencia de tipos cuando el valor ya deja claro el tipo.
- Declara constantes para valores que no cambian.
- Mantén `main` pequeño y fácil de leer.

## Errores comunes

- Mezclar `:=` con redeclaraciones innecesarias.
- Usar `var` en todas partes aunque la inferencia sea más clara.
- No entender los zero values y asumir que una variable viene inicializada con datos útiles.
- Poner demasiada lógica dentro de `main`.

## Conceptos del módulo

### Instalación

Instala Go desde el sitio oficial y valida con `go version`. A nivel práctico, lo importante es que el comando `go` esté disponible en tu terminal.

### `go mod`

`go mod` administra dependencias y define la identidad del proyecto. Un módulo moderno empieza con un archivo `go.mod`.

### `package main`

Todo programa ejecutable arranca en un paquete llamado `main`. Si el paquete no se llama así, Go lo trata como una librería.

### `func main`

La función `main()` es el punto de entrada del programa. Cuando ejecutas `go run`, Go compila y luego invoca esa función.

### `fmt.Println`

Es la forma más simple de escribir texto en consola. La usarás muchísimo para aprender, depurar y construir CLIs simples.

### Cómo ejecutar programas

- `go run ./01-fundamentals/examples/basic`
- `go run ./01-fundamentals/examples/practical`
- `go build ./01-fundamentals/examples/basic`

### Variables y tipos básicos

- `string`: texto como nombres, emails o estados.
- `int`: números enteros como cantidades o puertos.
- `float64`: decimales como precios o métricas.
- `bool`: banderas lógicas como `isAdmin` o `debug`.
- `const`: valores inmutables como tasas o nombres de servicio.
- inferencia de tipos: `name := "api"` evita ruido cuando el tipo es obvio.
- zero values: si no inicializas, Go usa un valor por defecto seguro.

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
