package persistence

import (
	"database/sql"

	"knowledge-base/domain/configuration"
)

type ConfigurationRepositoryImpl struct {
	db *sql.DB
}

func NewConfigurationRepositoryImpl(db *sql.DB) *ConfigurationRepositoryImpl {
	return &ConfigurationRepositoryImpl{db: db}
}

func (r *ConfigurationRepositoryImpl) Get(key configuration.ConfigurationKey) (*configuration.Configuration, error) {
	row := r.db.QueryRow(`SELECT config_key, config_value, description FROM configurations WHERE config_key = ?`, key)
	
	var configKey, configValue, description string
	err := row.Scan(&configKey, &configValue, &description)
	if err == sql.ErrNoRows {
		return nil, configuration.ErrConfigNotFound
	}
	if err != nil {
		return nil, err
	}
	
	config := configuration.ConfigurationFromData(configKey, configValue, description)
	return &config, nil
}

func (r *ConfigurationRepositoryImpl) Set(key configuration.ConfigurationKey, value string, description string) error {
	_, err := r.db.Exec(`INSERT INTO configurations (config_key, config_value, description) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE config_value = VALUES(config_value), description = VALUES(description)`, key, value, description)
	return err
}

func (r *ConfigurationRepositoryImpl) List() ([]configuration.Configuration, error) {
	rows, err := r.db.Query(`SELECT config_key, config_value, description FROM configurations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var configs []configuration.Configuration
	for rows.Next() {
		var configKey, configValue, description string
		if err := rows.Scan(&configKey, &configValue, &description); err != nil {
			return nil, err
		}
		configs = append(configs, configuration.ConfigurationFromData(configKey, configValue, description))
	}
	
	return configs, nil
}

func (r *ConfigurationRepositoryImpl) Delete(key configuration.ConfigurationKey) error {
	_, err := r.db.Exec(`DELETE FROM configurations WHERE config_key = ?`, key)
	return err
}