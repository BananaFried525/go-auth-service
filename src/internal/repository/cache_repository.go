package repository

type CacheRepository interface {
	Get(key string) (string, error)
	Set(key string, value string) error
	Delete(key string) error
	// GetTime(key string) (int64, error)
}
