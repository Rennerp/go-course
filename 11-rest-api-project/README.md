# 11. Proyecto REST API

## Qué es

Este módulo junta varios conceptos del curso para construir una API HTTP pequeña pero limpia usando `net/http`, JSON, handlers, middleware y una estructura simple de paquetes.

## Por qué existe

La mayoría de usos profesionales de Go están cerca de APIs, workers y servicios de red. Este proyecto enseña cómo unir tipos, funciones, errores y paquetes en algo útil.

## Cuándo usarlo

Cuando quieras construir un servicio HTTP sencillo, bien organizado y fácil de extender antes de adoptar frameworks más pesados.

## Qué vas a aprender aquí

En este módulo vas a leer la sintaxis básica de una API en Go:

- handlers HTTP
- rutas con `http.ServeMux`
- lectura y escritura de JSON
- códigos de estado
- middleware simple

## Sintaxis clave

```go
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
```

Qué debes notar:

- Un handler recibe `http.ResponseWriter` y `*http.Request`.
- Las cabeceras se configuran antes de escribir la respuesta.
- `json.NewEncoder(w).Encode(...)` serializa directamente al response.

## Routing y middleware

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /health", healthHandler)

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
```

Ideas importantes:

- `ServeMux` moderno permite patrones como `GET /health`.
- El middleware envuelve handlers sin duplicar lógica.
- Go resuelve mucho con la librería estándar antes de necesitar frameworks.

## Buenas prácticas

- Mantén los handlers pequeños.
- Separa almacenamiento, transporte HTTP y arranque del programa.
- Valida input antes de mutar estado.
- Devuelve JSON consistente.
- Usa middleware para preocupaciones transversales como logging.

## Errores comunes

- Meter toda la lógica dentro del handler.
- Mezclar reglas de negocio con serialización JSON.
- No establecer códigos de estado adecuados.
- No cerrar la puerta a imports accidentales en detalles internos.

## Conceptos del módulo

### `net/http`

Es suficiente para construir APIs pequeñas y medianas.

### Routing básico

Con `http.ServeMux` moderno puedes registrar rutas claras y mantener el router simple.

### JSON

`encoding/json` serializa y deserializa payloads comunes en APIs.

### Handlers y middleware

Los handlers manejan requests. El middleware agrega comportamiento alrededor del handler sin duplicación.

### Estructura limpia

`cmd/` inicia la app, `internal/` guarda detalles internos y los handlers coordinan entrada y salida.

## Ejemplos

- `examples/basic`: API mínima con healthcheck y listado de usuarios.
- `examples/practical`: API de productos con store en memoria, middleware y separación en paquetes.

## Ejercicios

1. Crear un endpoint `/health`.
2. Aceptar JSON en un `POST /products`.
3. Listar pedidos desde memoria.
4. Agregar middleware de logging.
5. Montar una mini API con `cmd/` e `internal/`.

## Comandos del módulo

```bash
go run ./11-rest-api-project/examples/basic
go run ./11-rest-api-project/examples/practical/cmd/api
go run ./11-rest-api-project/solutions/exercise-05/cmd/api
```
