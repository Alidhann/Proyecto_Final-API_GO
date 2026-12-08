# API de recetas

API REST en Go para la app Android de recetas. El alcance incluye tres endpoints
GET de recetas respaldados por PostgreSQL: catálogo/búsqueda, detalle y recetas
similares. `GET /salud` verifica la conexión con la base de datos.

El catálogo, el detalle y las recetas similares leen de PostgreSQL. También hay
la ruta de diagnóstico `GET /salud`, que verifica la conexión con PostgreSQL.

El contrato está documentado en [`docs/contrato.md`](docs/contrato.md). La URL
pública se añadirá cuando el profesor despliegue la API en Kubernetes.
