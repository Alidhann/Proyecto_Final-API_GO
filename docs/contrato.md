# Contrato de la API de recetas para Android

Base en desarrollo: `http://127.0.0.1:8080`
Base en producción: pendiente; el profesor proporcionará la URL del despliegue en Kubernetes cuando la API esté terminada.
Formato: JSON UTF-8. Fechas, cuando se incluyan, usan RFC 3339 en UTC.

La conexión a PostgreSQL se configura mediante `DATABASE_URL`, el puerto HTTP
mediante `PORT` y los orígenes CORS mediante `CORS_ORIGENES` (lista de orígenes
separados por comas; vacía por defecto). No se incluyen credenciales reales en
el repositorio; `.env.example` contiene solo valores de muestra.

La API debe conectarse con el rol de solo lectura `API_DB_USER`, distinto del
administrador `POSTGRES_USER`. Compose provisiona sus permisos al iniciar; la
contraseña de la aplicación se configura mediante `API_DB_PASSWORD` y debe
coincidir con la credencial de `DATABASE_URL`. En producción, provisiona el rol
equivalente mediante el gestor de secretos y el proceso de despliegue.

## Alcance

La app Android consume tres operaciones de recetas, todas de lectura:

1. Listar recetas por páginas y buscar por texto.
2. Obtener el detalle de una receta por ID.
3. Obtener recetas similares para una receta por ID.

`GET /salud` es una comprobación técnica de la API y su conexión con PostgreSQL; no sustituye ni cuenta como uno de los tres endpoints de recetas. Las tres operaciones de lectura usan PostgreSQL. No hay endpoints de escritura: las recetas se administran mediante la base de datos.

## Entidad de receta

Los nombres y tipos de los campos de recetas mantienen compatibilidad con los DTO Android actuales. La API puede incluir campos adicionales, porque el cliente configura `ignoreUnknownKeys = true`.

```json
{
  "id": 41,
  "title": "Sopa casera de verduras",
  "image": null,
  "summary": "Caldo ligero con verduras de temporada.",
  "healthScore": 94.0,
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
          "step": "Cortar las verduras en trozos pequeños."
        }
      ]
    }
  ],
  "createdAt": "2026-12-07T08:30:00Z",
  "updatedAt": "2026-12-07T08:30:00Z"
}
```

- `id` es un entero positivo.
- `title` es texto obligatorio.
- `image` y `summary` son cadenas o `null`.
- `healthScore` es un número o `null`; `servings` y `readyInMinutes` son enteros o `null`.
- `extendedIngredients` contiene objetos con `original`.
- `analyzedInstructions` contiene grupos de instrucciones con `steps`; cada paso tiene `number` y `step`.
- Si no hay ingredientes o instrucciones, se devuelve una lista vacía, no `null`.
- `createdAt` y `updatedAt` son campos adicionales generados por el servidor; Android puede ignorarlos.

## Endpoints

| Método | Ruta | Parámetros | Respuesta exitosa | Errores |
|---|---|---|---|---|
| GET | `/salud` | -- | 200 `{"estado":"ok","bd":"ok"}` | 503 |
| GET | `/api/recetas` | `q` opcional, `pagina` opcional (0), `limite` opcional (10) | 200 lista paginada | 400, 500 |
| GET | `/api/recetas/{id}` | `id` entero positivo | 200 objeto de receta | 400, 404, 500 |
| GET | `/api/recetas/{id}/similares` | `id` entero positivo | 200 arreglo de recetas resumidas | 400, 404, 500 |

### Listar y buscar recetas

`GET /api/recetas?q=sopa&pagina=0&limite=10`

La paginación comienza en cero para corresponder con el cálculo actual del cliente Android (`offset = pagina * 10`, `number = 10`). `q` busca en el título. Si se omiten los parámetros, se usan `pagina=0` y `limite=10`. `pagina` debe ser un entero no negativo y `limite` un entero positivo.

La respuesta conserva la propiedad `results` que espera `RecipeListResponse`. Los metadatos de paginación son adicionales y el cliente actual los ignora.

```json
{
  "results": [
    {
      "id": 41,
      "title": "Sopa casera de verduras",
      "image": null
    }
  ],
  "total": 1,
  "pagina": 0,
  "limite": 10
}
```

Una búsqueda sin coincidencias devuelve `results: []` y `total: 0`.

### Obtener detalle

`GET /api/recetas/{id}`

Devuelve la entidad completa de receta definida arriba. Un ID con formato inválido produce 400; un ID que no existe produce 404.

### Obtener recetas similares

`GET /api/recetas/{id}/similares`

Devuelve una lista JSON de recetas resumidas:

```json
[
  {
    "id": 52,
    "title": "Crema dorada de calabaza",
    "image": null
  }
]
```

Si la receta existe y no tiene similares, devuelve `[]`. Si la receta indicada no existe, responde 404. La relación de similitud se almacena en PostgreSQL.

## Errores

Las respuestas de error usan este formato:

```json
{
  "error": {
    "codigo": "parametro_invalido",
    "mensaje": "El parámetro \"id\" debe ser un entero positivo"
  }
}
```

Códigos previstos: `no_encontrado`, `parametro_invalido`, `origen_no_permitido`, `limite_excedido`, `interno`, `metodo_no_permitido`.

- Parámetros o IDs inválidos: 400 y código `parametro_invalido`.
- Recurso inexistente: 404 y código `no_encontrado`.
- Método no admitido en una ruta: 405 y código `metodo_no_permitido`.
- Preflight CORS desde un origen no configurado: 403 y código `origen_no_permitido`.
- Exceso de solicitudes por IP: 429 y código `limite_excedido`; se devuelve `Retry-After`.
- Error inesperado o base de datos no disponible: 500 o 503 y código `interno`.

Todas las respuestas incluyen `X-Request-ID` para identificar la solicitud en los registros.

## Correspondencia con la app Android

| Operación del repositorio Android | Endpoint |
|---|---|
| `getRecipes(pagina, query)` | `GET /api/recetas?q=...&pagina=...&limite=10` |
| `getRecipeDetail(id)` | `GET /api/recetas/{id}` |
| `getSimilarRecipes(id)` | `GET /api/recetas/{id}/similares` |

Las recetas similares incluyen `image` como URL opcional. Android debe usar ese
valor directamente para mostrar la imagen; la API no construye ni descarga
imágenes de Spoonacular.

La URL pública no se fija en este contrato: se agregará cuando el profesor despliegue la API en Kubernetes.
