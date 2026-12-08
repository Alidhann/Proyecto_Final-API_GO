// Capa de configuración: lee el entorno y lo convierte en una estructura tipada.
// Se encarga de PORT y DATABASE_URL, con valores por defecto sensatos.
// NO lee archivos ni abre conexiones. La configuración va SOLO en variables de entorno
// para usar la misma imagen Docker en desarrollo y Kubernetes sin recompilar,
// y evitar que las credenciales queden escritas dentro del código.

package config
