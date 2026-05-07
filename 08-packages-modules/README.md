# 08. Paquetes y módulos

## Qué es

Los paquetes organizan código relacionado. Los módulos agrupan paquetes y dependencias bajo un `go.mod`.

## Por qué existe

A medida que un proyecto crece, un solo archivo o paquete deja de ser suficiente. Separar código por responsabilidad mejora mantenimiento, pruebas y claridad.

## Cuándo usarlo

Cuando tu aplicación tenga varias responsabilidades: configuración, dominio, acceso a datos, handlers HTTP, servicios o utilidades compartidas.

## Qué vas a aprender aquí

En este módulo vas a conectar sintaxis de archivos con estructura de proyecto:

- cómo se declara un paquete
- cómo se importan otros paquetes
- cómo se exportan símbolos
- qué papel cumple `go.mod`
- cuándo usar `internal/` y `cmd/`

## Sintaxis clave

```go
package config

type Settings struct {
	Port int
	Env  string
}

func Default() Settings {
	return Settings{
		Port: 8080,
		Env:  "dev",
	}
}
```

Qué debes notar:

- Cada archivo empieza con `package nombre`.
- `Settings` y `Default` empiezan con mayúscula, así que son exportados.
- Un identificador en minúscula solo es visible dentro del paquete.

## Imports y módulo

```go
package main

import (
	"fmt"

	"go-course/08-packages-modules/examples/basic/config"
)

func main() {
	settings := config.Default()
	fmt.Println(settings.Port)
}
```

Ideas importantes:

- El path de import sale del nombre del módulo y su estructura interna.
- `main` ensambla piezas de otros paquetes.
- `internal/` sirve para impedir imports desde fuera del árbol permitido.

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
