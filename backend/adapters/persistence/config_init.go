package persistence

import (
	"knowledge-base/domain/configuration"
)

func InitializeDefaultConfigs(repo *ConfigurationRepositoryImpl) error {
	defaultConfigs := []struct {
		key         string
		value       string
		description string
	}{
		{
			key:         "ai_models",
			value:       `["deepseek-v3.2", "qwen3.5-122b-a10b", "qwen3-72b-chat", "qwen3-14b-chat", "qwen3-7b-chat"]`,
			description: "AI模型列表配置",
		},
	}

	for _, cfg := range defaultConfigs {
		_, err := repo.Get(configuration.ConfigurationKey(cfg.key))
		if err == configuration.ErrConfigNotFound {
			err = repo.Set(configuration.ConfigurationKey(cfg.key), cfg.value, cfg.description)
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}

	return nil
}