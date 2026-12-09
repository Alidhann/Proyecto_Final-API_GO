# API de recetas

API REST escrita en Go para la aplicación Android de recetas. Sustituye el
consumo de Spoonacular y obtiene el catálogo, los detalles, las recetas
similares y las URL de imágenes desde PostgreSQL.

El alcance de recetas es deliberadamente de solo lectura: la API publica los
tres GET que consume la app y no tiene endpoints de escritura ni requiere API
key. La carga y administración de recetas se hace directamente en PostgreSQL
con una cuenta administrativa, no con la cuenta de ejecución de la API.

## Funcionalidad

| Método | Ruta | Propósito |
|---|---|---|
| GET | `/api/recetas?q=sopa&pagina=0&limite=10` | Listar y buscar por título con paginación |
| GET | `/api/recetas/{id}` | Obtener detalle, ingredientes e instrucciones |
| GET | `/api/recetas/{id}/similares` | Obtener recetas similares |
| GET | `/salud` | Comprobar la API y su conexión con PostgreSQL |

El listado comienza en página `0`, usa un límite predeterminado de `10` y
admite hasta `100` elementos por página. El texto `q` admite hasta 100
caracteres. IDs, página y límite se validan; los errores HTTP tienen un formato
JSON común. El contrato completo y ejemplos de respuesta están en
[`docs/contrato.md`](docs/contrato.md).

Las imágenes no se almacenan como archivos en PostgreSQL: cada receta guarda
una URL HTTPS en `image`. Las imágenes actuales están alojadas en Cloudinary;
la API solo devuelve esas URL a Android.

## Arquitectura y decisiones

El código separa responsabilidades en cuatro capas para facilitar su
mantenimiento y pruebas:

1. **Dominio (`internal/domain`)**: modelos de receta, filtros y reglas de
   validación independientes de HTTP y PostgreSQL.
2. **Servicio (`internal/service`)**: coordina los casos de uso y aplica la
   validación del dominio antes de consultar el repositorio.
3. **Repositorio (`internal/repository`)**: implementa el acceso a PostgreSQL
   mediante `pgx`. Las consultas usan parámetros SQL posicionales para separar
   datos de instrucciones y mitigar inyección SQL.
4. **HTTP (`internal/httpapi`)**: rutas, handlers, validación de parámetros,
   serialización JSON, errores, CORS y limitación de solicitudes.

`cmd/api` compone estas capas: carga configuración, abre y verifica el pool de
PostgreSQL y arranca el servidor. `internal/config` valida la configuración
recibida mediante variables de entorno.

### Persistencia y datos

- `migrations/000001_recetas.up.sql` define recetas, ingredientes, grupos y
  pasos de instrucciones, y relaciones de recetas similares con claves
  foráneas, restricciones y claves primarias.
- `migrations/000001_recetas.down.sql` contiene la migración de bajada.
- `migrations/semilla.sql` carga diez recetas de ejemplo y sus relaciones.
- La semilla y el esquema se ejecutan automáticamente por la imagen de
  PostgreSQL **solo al inicializar un volumen vacío**. Editar esos archivos no
  vuelve a aplicarlos a una base que ya existe.
- Los datos se guardan en el volumen Docker `recetas-api-pgdata`; detener o
  recrear contenedores no lo borra. `docker compose down -v` sí elimina el
  volumen y los datos.

### Seguridad aplicada

- La API usa el rol `API_DB_USER`, separado de `POSTGRES_USER`, con permisos
  de solo lectura. El servicio Compose `db-permissions` lo crea o actualiza
  antes de iniciar la API; el SQL está en
  [`scripts/provision_api_role.sql`](scripts/provision_api_role.sql).
- La cuenta de administración se reserva para tareas explícitas de base de
  datos; el contenedor de API no recibe esa cuenta.
- Las consultas de búsqueda y detalle están parametrizadas; los parámetros de
  entrada tienen límites.
- El middleware limita cada IP a 60 solicitudes por minuto con una ráfaga
  máxima de 10 y responde `429` con `Retry-After`. Es un limitador en memoria
  de una sola instancia. En Kubernetes, también se debe limitar tráfico en el
  Ingress/gateway y configurar correctamente la IP de cliente confiable.
- CORS permite solo los orígenes indicados en `CORS_ORIGENES`. CORS protege el
  acceso desde navegadores, no es autenticación y normalmente no es necesario
  para una app Android nativa.
- En desarrollo, Compose publica API y PostgreSQL solo en `127.0.0.1`. El
  contenedor de la API corre como usuario no root.
- HTTPS/TLS para producción aún queda a cargo del Ingress o proxy de
  Kubernetes. No se debe publicar la API en producción por HTTP sin una capa
  TLS.

## Estructura del repositorio

```text
cmd/api/                       Punto de entrada y ensamblado de dependencias
internal/config/               Lectura y validación de variables de entorno
internal/domain/               Modelos, errores y reglas del dominio
internal/service/              Casos de uso e interfaces (puertos)
internal/repository/           Consultas PostgreSQL con pgx
internal/httpapi/               Rutas, handlers y middleware HTTP
migrations/                     Esquema, bajada y datos iniciales
scripts/                        Provisionamiento del rol de solo lectura
docs/contrato.md                Contrato de la API para Android
compose.yaml                    Orquestación local de PostgreSQL y API
Dockerfile                      Construcción multi-stage de la imagen Go
.env.example                    Plantilla de configuración local
```

La carpeta `internal` mantiene los paquetes como implementación privada del
módulo Go. `cmd/api` deja separado el proceso ejecutable del código de dominio.
Las migraciones y scripts SQL viven fuera de Go porque describen estructura y
operaciones de base de datos.

## Configuración y ejecución local

Requisitos: Go compatible con la versión indicada en [`go.mod`](go.mod),
Docker Desktop con Docker Compose y un emulador Android Studio si se prueba la
app.

1. Copia `.env.example` a `.env` y configura las credenciales locales. `.env`
   está excluido de Git y no debe compartirse ni confirmarse.
2. `API_DB_USER` debe ser distinto de `POSTGRES_USER`. Usa la misma contraseña
   URL-safe en `API_DB_PASSWORD` y en `DATABASE_URL`. Esta plantilla usa
   `sslmode=disable` solo para la red local de Compose.
3. Desde la raíz del proyecto, inicia los servicios:

   ```powershell
   docker compose up -d --build
   docker compose ps
   ```

4. Comprueba la salud y los endpoints:

   ```powershell
   curl.exe -i http://127.0.0.1:8080/salud
   curl.exe -i "http://127.0.0.1:8080/api/recetas?q=sopa&pagina=0&limite=10"
   curl.exe -i http://127.0.0.1:8080/api/recetas/1
   curl.exe -i http://127.0.0.1:8080/api/recetas/1/similares
   ```

   `/salud` debe responder `200` con `{"estado":"ok","bd":"ok"}`. Para el
   emulador Android, el host local se alcanza con
   `http://10.0.2.2:8080`; `127.0.0.1` es la dirección para probar desde la
   computadora. La app usa HTTP únicamente en desarrollo y no envía API key.

El puerto API del host se controla con `API_HOST_PORT`; `API_PORT` es el puerto
dentro del contenedor. El puerto PostgreSQL del host se controla con
`DB_PUERTO`.

Para administrar o poblar la base local con la cuenta administrativa:

```powershell
docker compose exec db psql -U recetas -d recetas
```

Si cambiaste `POSTGRES_USER` o `POSTGRES_DB`, usa los valores de tu `.env`.
Las escrituras manuales en la base son visibles desde los GET sin reiniciar la
API. No uses `docker compose down -v` salvo que quieras eliminar
deliberadamente la base persistida.

## Variables de entorno

| Variable | Uso |
|---|---|
| `POSTGRES_DB` | Base de datos local |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` | Cuenta administrativa de inicialización |
| `API_DB_USER` / `API_DB_PASSWORD` | Cuenta de ejecución de solo lectura |
| `DATABASE_URL` | Conexión de la API al servicio `db` |
| `API_PORT` / `API_HOST_PORT` | Puerto de la API dentro del contenedor y en el host |
| `DB_PUERTO` | Puerto PostgreSQL publicado en el host |
| `CORS_ORIGENES` | Orígenes web permitidos, separados por comas; vacío por defecto |
| `PORT` | Puerto que usa el servidor Go cuando se ejecuta fuera de Compose |

## Pruebas y logs

Desde la raíz del módulo:

```powershell
go test ./...
go vet ./...
```

Las pruebas HTTP usan `httptest`; las pruebas del limitador verifican `429` y
la cuota independiente por IP. Las pruebas unitarias no sustituyen la prueba
de integración con PostgreSQL real.

Para ver los logs en vivo:

```powershell
docker compose logs -f api
```

Presiona `Ctrl+C` para dejar de seguir los logs; eso no detiene los
contenedores.

## Estado del despliegue

La API ya se integra localmente con la app Android y PostgreSQL. La URL pública
y el despliegue en Kubernetes quedan pendientes de la infraestructura del
profesor. Antes de exposición pública, se debe terminar TLS en el Ingress,
guardar credenciales como secretos y aplicar límites de tasa en el gateway.
