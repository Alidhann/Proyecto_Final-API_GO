package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const puertoPredeterminado = 8080

type Config struct {
	DatabaseURL    string
	Port           int
	AllowedOrigins []string
}

func Load() (Config, error) {
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL es obligatorio")
	}

	port := puertoPredeterminado
	if valor := strings.TrimSpace(os.Getenv("PORT")); valor != "" {
		numero, err := strconv.Atoi(valor)
		if err != nil || numero < 1 || numero > 65535 {
			return Config{}, fmt.Errorf("PORT debe ser un entero entre 1 y 65535")
		}
		port = numero
	}

	origins, err := parseOrigins(os.Getenv("CORS_ORIGENES"))
	if err != nil {
		return Config{}, err
	}

	return Config{
		DatabaseURL:    databaseURL,
		Port:           port,
		AllowedOrigins: origins,
	}, nil
}

func parseOrigins(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	origins := strings.Split(value, ",")
	for i := range origins {
		origin := strings.TrimSpace(origins[i])
		parsed, err := url.Parse(origin)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
			parsed.Host == "" || parsed.User != nil || parsed.Path != "" ||
			parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, fmt.Errorf("CORS_ORIGENES contiene un origen inválido: %q", origin)
		}
		origins[i] = origin
	}
	return origins, nil
}
