package config

import "github.com/MaksimBBB/maks-file-renamer/model"

type Config struct {
	Dir     string
	Pattern string
	Rule    model.Rule
}

func NewConfig(dir, pattern string, r model.Rule) *Config {
	if dir == "" {
		dir = "./test_files/"
	}
	if pattern == "" {
		pattern = "*.*"
	}
	return &Config{Dir: dir, Pattern: pattern, Rule: r}
}
