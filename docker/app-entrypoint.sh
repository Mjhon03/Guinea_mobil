#!/bin/sh

# Activamos el modo estricto para detener la ejecución ante cualquier error.
set -e

# Habilitamos la detección de fallos en pipelines para evitar estados inconsistentes.
set -o pipefail

# Informamos el host objetivo de la base de datos utilizando un valor por defecto.
DB_HOST="${DATABASE_HOST:-db}"

# Informamos el puerto de la base de datos con un valor por defecto común.
DB_PORT="${DATABASE_PORT:-5432}"

# Informamos el nombre de la base de datos que se utilizará para las migraciones.
DB_NAME="${DATABASE_NAME:-hexagonal}"

# Informamos el usuario que se utilizará para autenticarse contra PostgreSQL.
DB_USER="${DATABASE_USER:-postgres}"

# Capturamos la contraseña para autenticación o usamos un valor conocido.
DB_PASSWORD="${DATABASE_PASSWORD:-postgres}"

# Configuramos la variable PGPASSWORD para que pg_isready utilice la contraseña anterior.
export PGPASSWORD="$DB_PASSWORD"

# Mostramos en logs que estamos esperando a que la base de datos se encuentre lista.
echo "Esperando a que la base de datos esté lista en ${DB_HOST}:${DB_PORT}..."

# Bloqueamos la ejecución hasta que pg_isready confirme que PostgreSQL acepta conexiones.
until pg_isready -h "$DB_HOST" -p "$DB_PORT" -d "$DB_NAME" -U "$DB_USER"; do
	# Informamos que seguimos esperando antes de reintentar.
	echo "Base de datos no disponible, reintentando en 2 segundos..."
	# Esperamos un breve intervalo para no saturar al servidor.
	sleep 2
done

# Registramos que la base de datos ya aceptó conexiones.
echo "Base de datos disponible, ejecutando migraciones..."

# Ejecutamos las migraciones SQL pendientes utilizando la URL completa recibida por entorno.
/app/migrate -path /app/db/migrations -database "${DATABASE_URL}" up

# Registramos la finalización de las migraciones antes de iniciar el servicio HTTP.
echo "Migraciones aplicadas, iniciando servidor..."

# Lanzamos el binario principal de la aplicación tratando la señal SIGTERM correctamente.
exec /app/server

