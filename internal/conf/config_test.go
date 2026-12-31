package conf

import "testing"

func TestEnvironmentOverridesDeploymentConfiguration(t *testing.T) {
	values := map[string]string{
		"KRATOS_DATABASE_SOURCE": "host=postgres password=secret dbname=beer", "KRATOS_REDIS_ADDR": "redis:6379",
		"KRATOS_AUTH_JWT_SECRET": "a-secure-secret-over-16", "KRATOS_AUTH_JWT_ISSUER": "issuer-env", "KRATOS_AUTH_JWT_AUDIENCE": "audience-env",
		"KRATOS_SEED_ADMIN_EMAIL": "root@beer.shop", "KRATOS_SEED_ADMIN_PASSWORD": "Root123!",
		"KRATOS_SEED_DEMO_EMAIL": "guest@beer.shop", "KRATOS_SEED_DEMO_PASSWORD": "Guest123!",
		"KRATOS_SERVER_CORS_ORIGINS": "https://shop.example.com, https://admin.example.com",
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
	bootstrap := &Bootstrap{}
	applyEnvironment(bootstrap)
	if bootstrap.Database.Source != values["KRATOS_DATABASE_SOURCE"] || bootstrap.Redis.Address != "redis:6379" {
		t.Fatalf("database/redis env not applied: %+v", bootstrap)
	}
	if bootstrap.Auth.Jwt.Secret != values["KRATOS_AUTH_JWT_SECRET"] || bootstrap.Auth.Jwt.Issuer != "issuer-env" || bootstrap.Auth.Jwt.Audience != "audience-env" {
		t.Fatalf("JWT env not applied: %+v", bootstrap.Auth.Jwt)
	}
	if bootstrap.Seed.Admin.Email != "root@beer.shop" || bootstrap.Seed.Admin.Password != "Root123!" || bootstrap.Seed.Demo.Email != "guest@beer.shop" || bootstrap.Seed.Demo.Password != "Guest123!" {
		t.Fatalf("seed env not applied: %+v", bootstrap.Seed)
	}
	if len(bootstrap.Server.CorsOrigins) != 2 || bootstrap.Server.CorsOrigins[1] != "https://admin.example.com" {
		t.Fatalf("CORS env = %#v", bootstrap.Server.CorsOrigins)
	}
}

func TestLoadYAMLDefaults(t *testing.T) {
	bootstrap, err := Load("../../configs")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if bootstrap.Server.Http.Address != "0.0.0.0:8000" || bootstrap.Server.Grpc.Address != "0.0.0.0:9000" || bootstrap.Database.Source == "" {
		t.Fatalf("unexpected config: %+v", bootstrap)
	}
	if bootstrap.Seed.Admin.Email != "admin@beer.shop" || bootstrap.Seed.Demo.Email != "demo@beer.shop" || bootstrap.Auth.Jwt.ExpiresIn == nil {
		t.Fatalf("seed/auth defaults missing: %+v", bootstrap)
	}
}
