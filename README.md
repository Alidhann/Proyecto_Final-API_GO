# API de recetas

API REST en Go para la app Android de recetas. El alcance incluye tres endpoints
GET de recetas respaldados por PostgreSQL: catálogo/búsqueda, detalle y recetas
similares. `GET /salud` verifica la conexión con la base de datos.

En la etapa actual, `GET /api/recetas` ya lista y busca datos directamente en
PostgreSQL; los endpoints de detalle y recetas similares quedan para los
siguientes pasos.

El contrato está documentado en [`docs/contrato.md`](docs/contrato.md). La URL
pública se añadirá cuando el profesor despliegue la API en Kubernetes.
