# 05. Structs y métodos

## Qué es

Un `struct` agrupa datos relacionados. Los métodos permiten asociar comportamiento a ese dato sin necesidad de clases tradicionales.

## Por qué existe

En backend modelamos entidades del dominio todo el tiempo: usuarios, productos, pedidos, carritos, facturas. Los structs hacen ese modelado explícito y fácil de mantener.

## Cuándo usarlo

Usa structs cuando varios campos juntos representen una sola idea de negocio. Usa métodos cuando una operación pertenezca naturalmente a ese dato.

## Buenas prácticas

- Nombra structs como entidades del dominio.
- Define métodos cuando el comportamiento esté muy ligado al struct.
- Usa receiver por valor para structs pequeños e inmutables.
- Usa receiver por puntero cuando necesites modificar estado o evitar copias.
- Prefiere composición antes que jerarquías artificiales.

## Errores comunes

- Convertir un struct en un contenedor sin comportamiento.
- Mezclar demasiadas responsabilidades en el mismo tipo.
- Usar receiver por puntero sin necesidad.
- Copiar structs grandes por valor de forma accidental.

## Conceptos del módulo

### `struct`

Permite agrupar campos con significado común, por ejemplo `User`, `Product` u `Order`.

### Métodos

Son funciones con receiver. Ayudan a expresar comportamiento como `order.Total()` o `user.IsActive()`.

### Receiver por valor

Conviene cuando el método no modifica el estado y el tipo es pequeño.

### Receiver por puntero

Se usa para modificar el struct o evitar copias grandes.

### Composición

Go favorece combinar structs en lugar de herencia clásica. Es muy útil para direcciones, metadata o respuestas HTTP.

## Ejemplos

- `examples/basic`: struct de producto con métodos por valor y por puntero.
- `examples/practical`: pedido compuesto por cliente y dirección con cálculo de total.

## Ejercicios

1. Crear un `User` con un método descriptivo.
2. Modelar un `Product` con método de disponibilidad.
3. Actualizar saldo con receiver por puntero.
4. Componer un `Order` con `Customer` y `Address`.
5. Crear un carrito con métodos para agregar items y calcular total.

## Comandos del módulo

```bash
go run ./05-structs-methods/examples/basic
go run ./05-structs-methods/examples/practical
go run ./05-structs-methods/solutions/exercise-05
```
