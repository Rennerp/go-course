# 07. Manejo de errores

## Qué es

En Go los errores son valores. No se lanzan excepciones para el flujo normal; en su lugar, las funciones suelen devolver `resultado, error`.

## Por qué existe

El enfoque explícito hace más visible qué puede fallar. Esto es muy valioso en backend, donde IO, parsing, validaciones y dependencias externas fallan con frecuencia.

## Cuándo usarlo

Siempre que una operación pueda fallar por una razón relevante: abrir archivos, validar input, consultar bases de datos, parsear JSON o hablar con servicios externos.

## Qué vas a aprender aquí

En este módulo vas a escribir el patrón de errores más común en Go:

- devolver `error` como segundo valor
- comprobar errores inmediatamente
- crear errores simples
- envolver errores con contexto
- inspeccionar causas con `errors.Is` y `errors.As`

## Sintaxis clave

```go
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}

	return a / b, nil
}
```

Qué debes notar:

- El resultado válido y el error se devuelven juntos.
- Cuando hay error, el valor principal suele volver en zero value.
- `nil` indica ausencia de error.

## Wrapping e inspección

```go
result, err := divide(10, 0)
if err != nil {
	return fmt.Errorf("cannot calculate invoice total: %w", err)
}

if errors.Is(err, os.ErrNotExist) {
	fmt.Println("archivo no encontrado")
}
```

Ideas importantes:

- `fmt.Errorf(... %w ...)` preserva el error original.
- El wrapping añade contexto sin perder la causa.
- `errors.Is` permite comprobar si una cadena de errores contiene una causa concreta.

## Buenas prácticas

- Comprueba errores justo después de la llamada.
- Añade contexto con `fmt.Errorf`.
- Usa wrapping con `%w` para no perder la causa original.
- Crea errores custom cuando el dominio necesite más información.
- No ocultes errores con mensajes genéricos.

## Errores comunes

- Ignorar el valor `error`.
- Reutilizar mensajes sin contexto.
- Devolver `nil` cuando realmente hubo fallo.
- Usar `panic` para errores esperables de negocio.

## Conceptos del módulo

### `error`

Es una interfaz muy pequeña con el método `Error() string`.

### `errors.New`

Sirve para crear errores simples y estáticos.

### `fmt.Errorf`

Permite construir mensajes dinámicos y hacer wrapping.

### Wrapping

Con `%w` puedes envolver un error y preservarlo para inspección posterior.

### Errores custom

Son útiles cuando quieres transportar metadatos, como un campo inválido o un código de negocio.

## Ejemplos

- `examples/basic`: validaciones simples con `errors.New` y `fmt.Errorf`.
- `examples/practical`: wrapping y un error custom para un pedido inválido.

## Ejercicios

1. Validar nombre de usuario.
2. Devolver error al dividir por cero.
3. Envolver un error de carga de archivo.
4. Crear un error custom de stock insuficiente.
5. Propagar contexto en un pipeline simple.

## Comandos del módulo

```bash
go run ./07-errors/examples/basic
go run ./07-errors/examples/practical
go run ./07-errors/solutions/exercise-05
```
