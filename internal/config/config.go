package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App     AppConfig     `yaml:"app"`
	Game    GameConfig    `yaml:"game"`
	Engine  EngineConfig  `yaml:"engine"`
}

type AppConfig struct {
	SaveDirectory string `yaml:"save_directory"`
}

type GameConfig struct {
	EloLevel int `yaml:"elo_level"` // Stockfish ELO level (800-2800)
}

type EngineConfig struct {
	StockfishPath string `yaml:"stockfish_path"` // Path to Stockfish executable
}

func LoadConfig() (*Config, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	appConfigDir := filepath.Join(configDir, "termichess")
	if err := os.MkdirAll(appConfigDir, 0755); err != nil {
		return nil, err
	}

	configPath := filepath.Join(appConfigDir, "config.yml")

	cfg := &Config{
		App: AppConfig{
			SaveDirectory: appConfigDir,
		},
		Game: GameConfig{
			EloLevel: 1500, // Default ELO
		},
		Engine: EngineConfig{
			StockfishPath: "", // Will be auto-detected
		},
	}

	if _, err := os.Stat(configPath); err == nil {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, err
		}

		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}

func SaveConfig(cfg *Config) error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	appConfigDir := filepath.Join(configDir, "termichess")
	configPath := filepath.Join(appConfigDir, "config.yml")

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

