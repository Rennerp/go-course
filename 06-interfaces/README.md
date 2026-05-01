# 06. Interfaces

## Qué es

Una interfaz describe comportamiento, no estructura. En Go se implementa de forma implícita: si un tipo tiene los métodos requeridos, satisface la interfaz.

## Por qué existe

Las interfaces ayudan a desacoplar piezas del sistema. Permiten cambiar implementaciones sin cambiar el código que las consume.

## Cuándo usarlo

Úsalas cuando quieras programar contra comportamiento: notificaciones, almacenamiento, pagos, colas, logs o cualquier dependencia intercambiable.

## Buenas prácticas

- Define interfaces pequeñas y enfocadas.
- Coloca la interfaz cerca del consumidor cuando tenga sentido.
- Usa interfaces para abstraer dependencias, no por costumbre.
- Empieza con tipos concretos y extrae interfaces cuando aparezca la necesidad real.

## Errores comunes

- Crear interfaces enormes.
- Definir interfaces antes de entender el problema.
- Usar una interfaz cuando un tipo concreto sería más claro.
- Esconder demasiada lógica detrás de una abstracción poco expresiva.

## Conceptos del módulo

### Problema que resuelven

Permiten reemplazar una implementación por otra sin tocar la lógica principal.

### Interfaces implícitas

No hay `implements`. Si el método existe con la firma correcta, el tipo ya cumple la interfaz.

### Polymorphism

Varios tipos distintos pueden responder al mismo contrato: por ejemplo `EmailSender` y `SMSSender`.

### Ejemplos prácticos

Notificadores, estrategias de descuento, repositorios o procesadores de jobs.

## Ejemplos

- `examples/basic`: notificaciones por email y SMS.
- `examples/practical`: almacenamiento de usuarios desacoplado de la lógica de alta.

## Ejercicios

1. Crear una interfaz `Notifier`.
2. Implementar una estrategia de descuento.
3. Abstraer un repositorio de productos.
4. Procesar pagos con varios providers.
5. Coordinar un worker que use una interfaz de cola.

## Comandos del módulo

```bash
go run ./06-interfaces/examples/basic
go run ./06-interfaces/examples/practical
go run ./06-interfaces/solutions/exercise-05
```
