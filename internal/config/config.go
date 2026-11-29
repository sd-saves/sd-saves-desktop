package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/ini.v1"
)

type DriveConfig struct {
	Folder string `ini:"folder"`
}

type SavesConfig struct {
	Dir string `ini:"dir"`
}

type Config struct {
	Drive DriveConfig `ini:"drive"`
	Saves SavesConfig `ini:"saves"`
}

func LoadOrCreate(path string) (Config, error) {
	cfg := defaultConfig()
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, saveFile(path, cfg)
	} else if err != nil {
		return cfg, err
	}
	f, err := ini.Load(path)
	if err != nil {
		return cfg, err
	}
	return cfg, f.MapTo(&cfg)
}

func defaultConfig() Config {
	return Config{
		Drive: DriveConfig{Folder: "st-saves"},
		Saves: SavesConfig{Dir: FindSavedFile()},
	}
}

func saveFile(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f := ini.Empty()
	if err := ini.ReflectFrom(f, &cfg); err != nil {
		return err
	}
	return f.SaveTo(path)
}
