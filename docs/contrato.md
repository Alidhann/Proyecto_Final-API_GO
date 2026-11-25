# Contrato de la API de recetas

Base en desarrollo: http://127.0.0.1:8080
Base en producción: https://RECETAS-ALI.onrender.com
Formato de intercambio: JSON, UTF-8. Fechas en RFC 3339 UTC.

## Recurso principal: receta

Los nombres y tipos de los campos de receta mantienen compatibilidad con los DTO actuales de Android. `id` y `title` son obligatorios en las respuestas; los demás campos son opcionales o pueden ser nulos según se indica.

```json
{
  "id": 41,
  "title": "Sopa de verduras",
  "category": "comida",
  "image": "https://RECETAS-ALI.onrender.com/media/platos/sopa-casera-de-verduras-41.jpg",
  "summary": "Una sopa sencilla de verduras.",
  "healthScore": 82.5,
  "servings": 4,
  "readyInMinutes": 35,
  "extendedIngredients": [
    {
      "original": "2 zanahorias"
    }
  ],
  "analyzedInstructions": [
    {
      "steps": [
        {
          "number": 1,
          "step": "Lavar y cortar las verduras."
        }
      ]
    }
  ],
  "createdAt": "2026-12-07T08:30:00Z",
  "updatedAt": "2026-12-07T08:30:00Z"
}
```

- `id` es un entero positivo generado por la API y compatible con el `Int` del DTO Android.
- `title` es texto obligatorio.
- `category` es una categoría de receta: `desayuno`, `comida`, `cena`, `postre` o `snack`.
- `image` y `summary` son cadenas o `null`.
- `healthScore` es un número o `null`; `servings` y `readyInMinutes` son enteros o `null`.
- `extendedIngredients` contiene objetos con `original`.
- `analyzedInstructions` contiene instrucciones con `steps`; cada paso tiene `number` y `step`.
- Si no hay ingredientes o instrucciones, se devuelve una lista vacía, no `null`.
- `createdAt` y `updatedAt` los genera el servidor. Android puede ignorarlos.

## Endpoints

Las páginas de recetas usan índice desde cero para corresponder con el paginado actual de Android. La búsqueda se aplica al título. La API lee las recetas desde PostgreSQL.

| # | Método | Ruta | Parámetros / cuerpo | Éxito | Errores |
|---|---|---|---|---|---|
| 0 | GET | `/salud` | -- | 200 `{"estado":"ok","bd":"ok"}` | 503 |
| 1 | GET | `/api/recetas` | `q` opcional, `pagina` opcional (0), `limite` opcional (10) | 200 lista paginada | 400, 500 |
| 2 | GET | `/api/recetas/{id}` | `id` entero positivo | 200 receta | 400, 404, 500 |
| 3 | GET | `/api/recetas/{id}/similares` | `id` entero positivo | 200 lista de recetas resumidas | 400, 404, 500 |
| 4 | POST | `/api/recetas` | cuerpo JSON de alta | 201 receta + `Location` | 400, 422, 500 |

### GET `/api/recetas`

Ejemplo: `GET /api/recetas?q=sopa&pagina=0&limite=10`

La respuesta mantiene la propiedad `results` que espera `RecipeListResponse`. Los metadatos de paginación son adicionales y el cliente Android actual los ignora.

```json
{
  "results": [
    {
      "id": 41,
      "title": "Sopa de verduras",
      "category": "comida",
      "image": "https://RECETAS-ALI.onrender.com/media/platos/sopa-casera-de-verduras-41.jpg"
    }
  ],
  "total": 1,
  "pagina": 0,
  "limite": 10
}
```

`pagina` debe ser un entero mayor o igual a cero; `limite`, un entero positivo. Si no se proporcionan, se usan `pagina=0` y `limite=10`. Una búsqueda sin coincidencias devuelve `results: []` y `total: 0`.

### GET `/api/recetas/{id}`

Devuelve el objeto completo de receta definido arriba. Si el ID tiene formato inválido, responde 400; si no existe, responde 404.

### GET `/api/recetas/{id}/similares`

Devuelve un arreglo JSON de recetas resumidas, cada una con `id`, `title` e `image`:

```json
[
  {
    "id": 52,
    "title": "Sopa de calabaza",
    "image": "https://RECETAS-ALI.onrender.com/media/platos/crema-dorada-de-calabaza-52.jpg"
  }
]
```

Si la receta existe y no tiene similares, devuelve `[]`. Si la receta indicada no existe, responde 404. El criterio para determinar similitud queda pendiente de definir al implementar el servicio.

### POST `/api/recetas`

Este endpoint permite guardar una receta en PostgreSQL. No lo consume la app Android actual; se incluye para cargar recetas mediante la API.

```json
{
  "title": "Sopa de verduras",
  "category": "comida",
  "image": "https://RECETAS-ALI.onrender.com/media/platos/sopa-casera-de-verduras-41.jpg",
  "summary": "Una sopa sencilla de verduras.",
  "healthScore": 82.5,
  "servings": 4,
  "readyInMinutes": 35,
  "extendedIngredients": [
    {
      "original": "2 zanahorias"
    }
  ],
  "analyzedInstructions": [
    {
      "steps": [
        {
          "number": 1,
          "step": "Lavar y cortar las verduras."
        }
      ]
    }
  ]
}
```

- `title` es obligatorio y no puede estar vacío.
- `category` es obligatoria y debe ser `desayuno`, `comida`, `cena`, `postre` o `snack`.
- Los demás campos son opcionales; las listas omitidas se guardan como listas vacías.
- El cliente no envía `id`, `createdAt` ni `updatedAt`; la API los genera.
- La respuesta es 201 con la receta creada y una cabecera `Location` que apunta a `/api/recetas/{id}`.
- Los campos obligatorios y reglas de validación descritos son una propuesta inicial para revisar antes de implementar.
- El control de acceso para crear recetas en producción queda pendiente de definir.

## Formato único de error

```json
{
  "error": {
    "codigo": "validacion",
    "mensaje": "Hay campos inválidos",
    "campos": {
      "title": "es obligatorio"
    }
  }
}
```

Códigos: `validacion` | `no_encontrado` | `json_invalido` | `parametro_invalido` | `interno`

El campo `campos` solo aparece cuando el código es `validacion`. Los errores de parámetros inválidos usan 400; un cuerpo JSON mal formado usa 400; los datos JSON bien formados que no pasan validación usan 422.

## Cabeceras y CORS

- Toda respuesta lleva `X-Request-ID`.
- La respuesta 201 incluye `Location` con la URL del recurso creado.
- Para clientes web, CORS expondrá `Location` y `X-Request-ID`.
- Origen local previsto para el cliente web: `http://127.0.0.1:5173`.
- El origen de producción del cliente web queda pendiente. No se habilitará un origen comodín por defecto.
- La app Android nativa no requiere CORS.

## Uso por los clientes

| Endpoint | Android | Cliente web |
|---|---|---|
| `GET /api/recetas` | Cargar páginas y buscar recetas | Catálogo y búsqueda |
| `GET /api/recetas/{id}` | Cargar el detalle | Ver detalle |
| `GET /api/recetas/{id}/similares` | Cargar recetas relacionadas en el detalle | No se usa en el ejemplo inicial |
| `POST /api/recetas` | No tiene consumidor en la app actual | Formulario para agregar receta |
| `GET /salud` | Comprobación técnica de API y conexión a PostgreSQL | Indicador de conexión |

La app actual construye la URL de imagen de recetas similares usando el dominio de Spoonacular. Al integrar esta API, habrá que actualizar `SimilarRecipeDto` y su mapper para leer `image` y eliminar esa dependencia.

Las migraciones SQL definirán y modificarán el esquema de PostgreSQL; son distintas de este contrato HTTP. La estrategia de migraciones y la carga inicial de datos se definirán en una etapa posterior.
