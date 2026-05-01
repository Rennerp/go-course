# 03. Funciones

## Qué es

Las funciones agrupan comportamiento reutilizable. Son la unidad básica para dividir reglas de negocio, validaciones y transformaciones de datos.

## Por qué existe

Sin funciones, `main` crecería demasiado rápido. Las funciones permiten dar nombres al comportamiento, probarlo mejor y reutilizarlo sin copiar y pegar código.

## Cuándo usarlo

Úsalas cuando una pieza de lógica tenga una responsabilidad clara: calcular totales, validar inputs, mapear datos o coordinar un flujo pequeño.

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
