package configuration

type ConfigurationRepository interface {
	Get(key ConfigurationKey) (*Configuration, error)
	Set(key ConfigurationKey, value string, description string) error
	List() ([]Configuration, error)
	Delete(key ConfigurationKey) error
}