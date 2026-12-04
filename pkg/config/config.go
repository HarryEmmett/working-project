package config

// Config holds all service configuration loaded from the environment.
// TODO: add fields as services need them (e.g. DatabaseURL, RedisURL, Port, Env).
type Config struct{}

// Load reads configuration from the environment and returns a Config.
// TODO: implement.
func Load() (*Config, error) {
	return nil, nil
}
