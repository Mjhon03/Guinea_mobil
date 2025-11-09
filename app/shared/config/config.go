package config

import (
	"fmt"
	"sync"

	"github.com/spf13/viper"
	"github.com/subosito/gotenv"
)

// Config encapsula toda la configuración cargada para la aplicación.
type Config struct {
	App       AppConfig         // Configuración general de la aplicación.
	HTTP      HTTPConfig        // Parámetros del servidor HTTP.
	Database  DatabaseConfig    // Ajustes de base de datos transaccional.
	RabbitMQ  RabbitMQConfig    // Conexión y colas de RabbitMQ.
	RateLimit RateLimitConfig   // Límite de peticiones por tenant.
	Feature   FeatureFlagConfig // Configuración de feature flags.
	Tracing   TracingConfig     // Flags de tracing/correlation id básicos.
	Logging   LoggingConfig     // Configuración del logger estructurado.
}

// AppConfig describe las opciones generales del servicio.
type AppConfig struct {
	Environment   string
	Name          string
	Version       string
	DefaultTenant string
}

// HTTPConfig controla los parámetros del servidor HTTP.
type HTTPConfig struct {
	Host string
	Port int
}

// DatabaseConfig contiene la información para conectarse a la base de datos transaccional.
type DatabaseConfig struct {
	URL                    string
	MaxIdleConns           int
	MaxOpenConns           int
	ConnMaxLifetimeMinutes int
}

// RabbitMQConfig especifica los datos de conexión y colas usadas para mensajería.
type RabbitMQConfig struct {
	URL          string
	Exchange     string
	CommandQueue string
	EventQueue   string
}

// RateLimitConfig define los límites de peticiones por tenant o IP.
type RateLimitConfig struct {
	RequestsPerMinute int
	Burst             int
}

// FeatureFlagConfig indica de dónde se deben cargar las banderas de características.
type FeatureFlagConfig struct {
	Source string
}

// TracingConfig activa o desactiva la generación de request IDs básicos.
type TracingConfig struct {
	Enabled bool
}

// LoggingConfig centraliza el formato y nivel del logger.
type LoggingConfig struct {
	Level  string // Nivel deseado (debug, info, warn, error).
	Format string // Formato de salida (json, console).
}

var (
	cfg  Config
	once sync.Once
	err  error
)

// Load carga la configuración sólo una vez y la retorna en memoria.
func Load() (*Config, error) {
	once.Do(func() {
		err = loadConfig()
	})
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// MustLoad es un helper que panic-ea si la configuración falla al cargarse.
func MustLoad() *Config {
	c, err := Load()
	if err != nil {
		panic(fmt.Errorf("config: %w", err))
	}
	return c
}

// loadConfig aplica defaults, lee variables de entorno y arma la estructura de Config.
func loadConfig() error {
	_ = gotenv.OverLoad(".env")

	viper.SetEnvPrefix("APP")
	viper.AutomaticEnv()

	setDefaults()

	cfg = Config{
		App: AppConfig{
			Environment:   viper.GetString("APP_ENV"),            // Ambiente actual (dev/prod).
			Name:          viper.GetString("APP_NAME"),           // Nombre del servicio.
			Version:       viper.GetString("APP_VERSION"),        // Versión desplegada.
			DefaultTenant: viper.GetString("APP_DEFAULT_TENANT"), // Tenant por defecto.
		},
		HTTP: HTTPConfig{
			Host: viper.GetString("HTTP_HOST"), // Host de escucha.
			Port: viper.GetInt("HTTP_PORT"),    // Puerto de escucha.
		},
		Database: DatabaseConfig{
			URL:                    viper.GetString("DATABASE_URL"),                    // Cadena de conexión completa.
			MaxIdleConns:           viper.GetInt("DATABASE_MAX_IDLE_CONNS"),            // Máximo de conexiones inactivas.
			MaxOpenConns:           viper.GetInt("DATABASE_MAX_OPEN_CONNS"),            // Máximo de conexiones abiertas.
			ConnMaxLifetimeMinutes: viper.GetInt("DATABASE_CONN_MAX_LIFETIME_MINUTES"), // Tiempo de vida de conexión.
		},
		RabbitMQ: RabbitMQConfig{
			URL:          viper.GetString("RABBITMQ_URL"),           // URL de conexión.
			Exchange:     viper.GetString("RABBITMQ_EXCHANGE"),      // Exchange principal.
			CommandQueue: viper.GetString("RABBITMQ_COMMAND_QUEUE"), // Cola de comandos.
			EventQueue:   viper.GetString("RABBITMQ_EVENT_QUEUE"),   // Cola de eventos.
		},
		RateLimit: RateLimitConfig{
			RequestsPerMinute: viper.GetInt("RATE_LIMIT_REQUESTS_PER_MINUTE"), // Límite por minuto.
			Burst:             viper.GetInt("RATE_LIMIT_BURST"),               // Estallido permitido.
		},
		Feature: FeatureFlagConfig{
			Source: viper.GetString("FEATURE_FLAG_SOURCE"), // Origen de flags.
		},
		Tracing: TracingConfig{
			Enabled: viper.GetBool("TRACING_ENABLED"), // Activa el middleware de tracing.
		},
		Logging: LoggingConfig{
			Level:  viper.GetString("APP_LOG_LEVEL"),  // Nivel solicitado vía entorno.
			Format: viper.GetString("APP_LOG_FORMAT"), // Formato de salida deseado.
		},
	}

	return nil
}

// setDefaults registra valores por defecto para toda la configuración.
func setDefaults() {
	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("APP_NAME", "hexagonal-backend")
	viper.SetDefault("APP_VERSION", "0.1.0")
	viper.SetDefault("APP_DEFAULT_TENANT", "public")
	viper.SetDefault("APP_LOG_LEVEL", "info")  // Nivel por defecto para logs.
	viper.SetDefault("APP_LOG_FORMAT", "json") // Formato JSON por defecto.

	viper.SetDefault("HTTP_HOST", "0.0.0.0")
	viper.SetDefault("HTTP_PORT", 8080)

	viper.SetDefault("DATABASE_URL", "postgres://user:password@localhost:5432/hexagonal?sslmode=disable")
	viper.SetDefault("DATABASE_MAX_IDLE_CONNS", 5)
	viper.SetDefault("DATABASE_MAX_OPEN_CONNS", 10)
	viper.SetDefault("DATABASE_CONN_MAX_LIFETIME_MINUTES", 30)

	viper.SetDefault("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	viper.SetDefault("RABBITMQ_EXCHANGE", "app.exchange")
	viper.SetDefault("RABBITMQ_COMMAND_QUEUE", "commands.users")
	viper.SetDefault("RABBITMQ_EVENT_QUEUE", "events.users")

	viper.SetDefault("RATE_LIMIT_REQUESTS_PER_MINUTE", 60)
	viper.SetDefault("RATE_LIMIT_BURST", 20)

	viper.SetDefault("FEATURE_FLAG_SOURCE", "env")
	viper.SetDefault("TRACING_ENABLED", true)
}
