# 12. Proyecto CLI

## Qué es

Una CLI es una herramienta que corre en terminal y recibe configuración mediante flags, argumentos y archivos.

## Por qué existe

Go es excelente para herramientas internas, automatizaciones, utilidades de soporte y procesamiento batch. Las CLIs son pequeñas, rápidas y fáciles de distribuir.

## Cuándo usarlo

Cuando necesites automatizar tareas, procesar archivos, generar reportes o exponer una utilidad de desarrollo o soporte.

## Buenas prácticas

- Usa `flag` para opciones simples.
- Valida argumentos antes de ejecutar trabajo.
- Devuelve errores con contexto claro.
- Mantén la lógica de negocio separada del parseo de entrada.
- Imprime mensajes útiles para el usuario final.

## Errores comunes

- Ignorar errores de lectura y escritura.
- Mezclar lógica de negocio con parsing de flags.
- No documentar valores por defecto.
- Escribir salidas ambiguas o poco accionables.

## Conceptos del módulo

### Flags

Sirven para configurar el comportamiento de la herramienta.

### Argumentos posicionales

Son útiles para indicar recursos concretos, como un archivo de entrada.

### Lectura y escritura de archivos

La librería estándar cubre gran parte de lo que una CLI necesita.

### Manejo de errores

Una buena CLI falla temprano y explica claramente qué salió mal.

## Ejemplos

- `examples/basic`: flags y argumentos básicos.
- `examples/practical`: lectura de archivo y escritura de un reporte.

## Ejercicios

1. Definir un flag de nombre.
2. Leer un argumento posicional.
3. Leer un archivo de texto.
4. Escribir un reporte a disco.
5. Crear una mini CLI para resumir pedidos.

## Comandos del módulo

```bash
go run ./12-cli-project/examples/basic --name Mila deploy
go run ./12-cli-project/examples/practical --input ./12-cli-project/examples/practical/orders.txt --output ./12-cli-project/examples/practical/report.txt
go run ./12-cli-project/solutions/exercise-05 --input ./12-cli-project/examples/practical/orders.txt
```
