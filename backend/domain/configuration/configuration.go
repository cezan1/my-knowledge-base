package configuration

import (
	"encoding/json"
	"errors"
)

var ErrConfigNotFound = errors.New("configuration not found")

type ConfigurationKey string

type Configuration struct {
	key         ConfigurationKey
	value       string
	description string
}

func ConfigurationFromData(key, value, description string) Configuration {
	return Configuration{
		key:         ConfigurationKey(key),
		value:       value,
		description: description,
	}
}

func (c Configuration) Key() ConfigurationKey {
	return c.key
}

func (c Configuration) Value() string {
	return c.value
}

func (c Configuration) Description() string {
	return c.description
}

func (c Configuration) GetValueAsJSON() (interface{}, error) {
	var result interface{}
	err := json.Unmarshal([]byte(c.value), &result)
	return result, err
}