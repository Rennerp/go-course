# 10. Testing

## Qué es

Go incluye un paquete estándar llamado `testing` para escribir pruebas unitarias, benchmarks y helpers de test sin depender de frameworks externos.

## Por qué existe

Las pruebas reducen regresiones, documentan comportamiento esperado y dan confianza para refactorizar.

## Cuándo usarlo

Úsalo para lógica de negocio, normalización de datos, handlers HTTP, integración entre componentes y puntos críticos de rendimiento.

## Qué vas a aprender aquí

En este módulo vas a reconocer la sintaxis mínima para probar código Go:

- funciones de test con `testing.T`
- table-driven tests
- benchmarks con `testing.B`
- dobles simples basados en interfaces

## Sintaxis clave

```go
func TestSubtotal(t *testing.T) {
	got := Subtotal(10, 3)
	want := 30.0

	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
```

Qué debes notar:

- El archivo debe terminar en `_test.go`.
- El nombre de la función empieza por `Test`.
- El parámetro `t *testing.T` te permite fallar el test y reportar mensajes.

## Table-driven tests y benchmarks

```go
func TestNormalize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "  Go  ", want: "go"},
		{input: "API", want: "api"},
	}

	for _, tc := range tests {
		got := Normalize(tc.input)
		if got != tc.want {
			t.Fatalf("input %q: got %q, want %q", tc.input, got, tc.want)
		}
	}
}

func BenchmarkNormalize(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Normalize("  Go API  ")
	}
}
```

Ideas importantes:

- Los table-driven tests reducen repetición y facilitan agregar casos.
- Los benchmarks se ejecutan muchas veces con `b.N`.
- En Go, un mock sencillo suele ser un `struct` que implementa una interfaz pequeña.

## Buenas prácticas

- Escribe pruebas pequeñas y legibles.
- Usa table-driven tests cuando pruebes varios casos similares.
- Nombra bien los casos.
- Mocks simples suelen bastar si la dependencia es una interfaz pequeña.
- Añade benchmarks solo cuando quieras comparar o medir caminos calientes.

## Errores comunes

- Probar demasiadas cosas a la vez.
- Hacer mocks complejos para lógica simple.
- Usar datos de prueba opacos.
- Medir con benchmarks irrelevantes.

## Conceptos del módulo

### `testing`

Proporciona `t *testing.T` para pruebas y `b *testing.B` para benchmarks.

### Table-driven tests

Permiten cubrir muchos casos de forma compacta y mantenible.

### Benchmarks

Sirven para comparar implementaciones o entender el coste de una función.

### Mocks básicos

En Go suelen construirse con structs pequeños que implementan una interfaz.

## Ejemplos

- `examples/basic`: pruebas unitarias, table-driven tests y benchmark.
- `examples/practical`: servicio de aprobación de pedidos probado con un mock notifier.

## Ejercicios

1. Probar una función de subtotal.
2. Crear table-driven tests para normalización.
3. Escribir un benchmark para slugify.
4. Probar un servicio con un mock.
5. Probar un handler HTTP simple.

## Comandos del módulo

```bash
go test ./10-testing/...
go test ./10-testing/examples/basic -bench .
go test ./10-testing/solutions/exercise-05 -v
```
