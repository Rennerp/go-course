# 08. Paquetes y módulos

## Qué es

Los paquetes organizan código relacionado. Los módulos agrupan paquetes y dependencias bajo un `go.mod`.

## Por qué existe

A medida que un proyecto crece, un solo archivo o paquete deja de ser suficiente. Separar código por responsabilidad mejora mantenimiento, pruebas y claridad.

## Cuándo usarlo

Cuando tu aplicación tenga varias responsabilidades: configuración, dominio, acceso a datos, handlers HTTP, servicios o utilidades compartidas.

## Buenas prácticas

- Usa `go.mod` desde el inicio.
- Agrupa archivos por responsabilidad, no por capricho.
- Mantén las APIs de paquete pequeñas y claras.
- Usa `internal/` para detalles que no deben importarse desde fuera.
- Deja `main` como punto de ensamblado, no como contenedor de lógica.

## Errores comunes

- Crear demasiados paquetes minúsculos.
- Mezclar `main`, dominio y utilidades en el mismo archivo.
- Exponer más símbolos de los necesarios.
- Diseñar una estructura “enterprise” antes de tener un problema real.

## Conceptos del módulo

### `go.mod`

Define el nombre del módulo y sus dependencias. Es el punto de partida de un proyecto moderno en Go.

### Imports

Permiten reutilizar paquetes internos y externos. Los imports deben comunicar dependencias de forma explícita.

### Paquetes internos

`internal/` restringe el uso de paquetes a un árbol concreto del proyecto. Es útil para detalles de implementación.

### Estructura de proyectos

Una convención común es separar `cmd/`, `internal/` y tipos del dominio según el tamaño del proyecto.

## Ejemplos

- `examples/basic`: un ejecutable pequeño que importa paquetes `config` y `report`.
- `examples/practical`: mini app con `cmd/` e `internal/catalog`.

## Ejercicios

1. Crear un paquete `config`.
2. Separar lógica de productos en un paquete.
3. Crear un paquete `orders` con un resumen.
4. Usar un paquete `internal/validator`.
5. Montar una mini app con `cmd/` e `internal/`.

## Comandos del módulo

```bash
go run ./08-packages-modules/examples/basic
go run ./08-packages-modules/examples/practical/cmd/app
go run ./08-packages-modules/solutions/exercise-05/cmd/app
```
