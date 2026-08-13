package config

import (
	"fmt"
	"io/ioutil"

	"gopkg.in/yaml.v3"
)

type Config struct {
	LintersSettings map[string]interface{} `yaml:"linters-settings"`
}

type Reader struct {
	cfgFile string
}

func NewReader(cfgFile string) *Reader {
	return &Reader{cfgFile: cfgFile}
}

func (r *Reader) Read() (*Config, error) {
	content, err := ioutil.ReadFile(r.cfgFile)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if err := r.migrateLintersSettings(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (r *Reader) migrateLintersSettings(cfg *Config) error {
	if cfg.LintersSettings == nil {
		return nil
	}

	var unusedSettings map[string]interface{}
	if settings, ok := cfg.LintersSettings["unused"]; ok {
		if settings != nil {
			us, ok := settings.(map[string]interface{})
			if !ok {
				return fmt.Errorf("invalid config for linter unused: settings must be a map")
			}
			unusedSettings = us
		}
	}

	for _, name := range []string{"deadcode", "structcheck", "varcheck"} {
		if settings, ok := cfg.LintersSettings[name]; ok {
			if settings == nil {
				delete(cfg.LintersSettings, name)
				continue
			}

			settingsMap, ok := settings.(map[string]interface{})
			if !ok {
				return fmt.Errorf("invalid config for deprecated linter %s: settings must be a map", name)
			}

			if unusedSettings == nil {
				unusedSettings = map[string]interface{}{}
			}
			for k, v := range settingsMap {
				unusedSettings[k] = v
			}
			delete(cfg.LintersSettings, name)
		}
	}

	if len(unusedSettings) > 0 {
		cfg.LintersSettings["unused"] = unusedSettings
	}

	return nil
}
