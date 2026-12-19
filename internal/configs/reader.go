package configs

type EnvReader interface {
    Get(key string) (string, bool)
    Load() error
}
