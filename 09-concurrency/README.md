# 09. Concurrencia

## Qué es

La concurrencia en Go permite ejecutar trabajo de forma cooperativa y coordinada. Sus herramientas principales son goroutines, channels y primitivas de sincronización del paquete `sync`.

## Por qué existe

Los servicios backend suelen esperar red, disco, bases de datos o colas. Poder coordinar trabajo concurrente de forma simple es una ventaja importante.

## Cuándo usarlo

Úsalo cuando tengas tareas independientes, IO paralelo, workers, timeouts o recursos compartidos que necesiten sincronización.

## Qué vas a aprender aquí

En este módulo vas a reconocer la sintaxis básica de concurrencia en Go:

- lanzar goroutines con `go`
- enviar y recibir datos con channels
- coordinar con `select`
- esperar grupos con `WaitGroup`
- proteger estado con `mutex`

## Sintaxis clave

```go
results := make(chan string)

go func() {
	results <- "pedido procesado"
}()

message := <-results
fmt.Println(message)
```

Qué debes notar:

- `go` lanza una función concurrentemente.
- `make(chan string)` crea un channel de `string`.
- `results <- "..."` envía un valor.
- `message := <-results` recibe un valor.

## `select` y sincronización

```go
select {
case msg := <-results:
	fmt.Println(msg)
case <-time.After(2 * time.Second):
	fmt.Println("timeout")
}
```

Ideas importantes:

- `select` espera varios canales al mismo tiempo.
- `time.After` se usa mucho para timeouts simples.
- Si varias goroutines comparten memoria, necesitas sincronización explícita.

## Buenas prácticas

- Empieza simple: una goroutine y un channel suelen bastar.
- Usa `context.Context` para cancelación y timeouts.
- Prefiere comunicar por channels antes que compartir memoria cuando tenga sentido.
- Usa `WaitGroup` para esperar grupos de trabajo.
- Protege estado compartido con `mutex` cuando realmente se comparte.

## Errores comunes

- Crear goroutines sin una forma de terminarlas.
- Bloquear channels por falta de lectores o escritores.
- Compartir estado sin sincronización.
- Usar concurrencia para trabajo que no la necesita.

## Conceptos del módulo

### Goroutines

Son ejecuciones ligeras iniciadas con `go`.

### Channels

Permiten comunicar datos entre goroutines de forma sincronizada.

### Buffered channels

Añaden una pequeña cola útil para pipelines y workers.

### `select`

Permite esperar varios channels a la vez, incluyendo timeouts.

### `WaitGroup`, `mutex` y `context`

Combinan espera coordinada, protección de estado y cancelación controlada.

## Ejemplos

- `examples/basic`: goroutines, channel y `WaitGroup`.
- `examples/practical`: mini worker pool con `context`, `mutex` y `select`.

## Ejercicios

1. Lanzar dos goroutines y esperar sus resultados.
2. Pasar mensajes por un channel.
3. Usar un buffered channel como cola.
4. Aplicar `select` con timeout.
5. Procesar pedidos con `WaitGroup`, `mutex` y `context`.

## Comandos del módulo

```bash
go run ./09-concurrency/examples/basic
go run ./09-concurrency/examples/practical
go run ./09-concurrency/solutions/exercise-05
```
