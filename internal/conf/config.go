package conf

import (
	"os"
	"strconv"
	"strings"

	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/file"
)

func Load(path string) (*Bootstrap, error) {
	source := config.New(config.WithSource(file.NewSource(path)))
	defer source.Close()
	if err := source.Load(); err != nil {
		return nil, err
	}
	var bootstrap Bootstrap
	if err := source.Scan(&bootstrap); err != nil {
		return nil, err
	}
	applyEnvironment(&bootstrap)
	return &bootstrap, nil
}

func env(key string) (string, bool) {
	value, ok := os.LookupEnv(key)
	return value, ok && strings.TrimSpace(value) != ""
}
func setEnv(key string, target *string) {
	if value, ok := env(key); ok {
		*target = value
	}
}

func applyEnvironment(bootstrap *Bootstrap) {
	if bootstrap.Database == nil {
		bootstrap.Database = &Database{}
	}
	if bootstrap.Redis == nil {
		bootstrap.Redis = &Redis{}
	}
	if bootstrap.Auth == nil {
		bootstrap.Auth = &Auth{}
	}
	if bootstrap.Auth.Jwt == nil {
		bootstrap.Auth.Jwt = &Auth_JWT{}
	}
	if bootstrap.Seed == nil {
		bootstrap.Seed = &Seed{}
	}
	if bootstrap.Seed.Admin == nil {
		bootstrap.Seed.Admin = &Seed_Account{}
	}
	if bootstrap.Seed.Demo == nil {
		bootstrap.Seed.Demo = &Seed_Account{}
	}
	if bootstrap.Server == nil {
		bootstrap.Server = &Server{}
	}
	setEnv("KRATOS_DATABASE_SOURCE", &bootstrap.Database.Source)
	setEnv("KRATOS_REDIS_ADDR", &bootstrap.Redis.Address)
	setEnv("KRATOS_REDIS_PASSWORD", &bootstrap.Redis.Password)
	if value, ok := env("KRATOS_REDIS_ENABLED"); ok {
		if parsed, err := strconv.ParseBool(value); err == nil {
			bootstrap.Redis.Enabled = parsed
		}
	}
	setEnv("KRATOS_AUTH_JWT_SECRET", &bootstrap.Auth.Jwt.Secret)
	setEnv("KRATOS_AUTH_JWT_ISSUER", &bootstrap.Auth.Jwt.Issuer)
	setEnv("KRATOS_AUTH_JWT_AUDIENCE", &bootstrap.Auth.Jwt.Audience)
	setEnv("KRATOS_SEED_ADMIN_EMAIL", &bootstrap.Seed.Admin.Email)
	setEnv("KRATOS_SEED_ADMIN_PASSWORD", &bootstrap.Seed.Admin.Password)
	setEnv("KRATOS_SEED_DEMO_EMAIL", &bootstrap.Seed.Demo.Email)
	setEnv("KRATOS_SEED_DEMO_PASSWORD", &bootstrap.Seed.Demo.Password)
	if value, ok := env("KRATOS_SERVER_CORS_ORIGINS"); ok {
		parts := strings.Split(value, ",")
		bootstrap.Server.CorsOrigins = make([]string, 0, len(parts))
		for _, part := range parts {
			if part = strings.TrimSpace(part); part != "" {
				bootstrap.Server.CorsOrigins = append(bootstrap.Server.CorsOrigins, part)
			}
		}
	}
}
