package config

type Config struct {
	Database struct {
		Host     string
		Port     string
		User     string
		Password string
		Name     string
	}
	Server struct {
		Port string
	}
	JWT struct {
		Secret string
	}
}

func Load() *Config {
	var cfg Config

	// База данных
	cfg.Database.Host = "localhost"
	cfg.Database.Port = "5432"
	cfg.Database.User = "postgres"
	cfg.Database.Password = "123"
	cfg.Database.Name = "online-store"

	// Сервер
	cfg.Server.Port = "8080"

	// JWT секрет (в продакшене брать из .env)
	cfg.JWT.Secret = "smeshariki-secret-key-change-in-production"

	return &cfg
}
