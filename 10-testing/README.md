# 10. Testing

## Qué es

Go incluye un paquete estándar llamado `testing` para escribir pruebas unitarias, benchmarks y helpers de test sin depender de frameworks externos.

## Por qué existe

Las pruebas reducen regresiones, documentan comportamiento esperado y dan confianza para refactorizar.

## Cuándo usarlo

Úsalo para lógica de negocio, normalización de datos, handlers HTTP, integración entre componentes y puntos críticos de rendimiento.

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
