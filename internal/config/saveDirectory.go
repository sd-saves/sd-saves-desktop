package config

import (
	"os"
	"path/filepath"
)

var candidates = defaultCandidates()

func defaultCandidates() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return []string{""}
	}
	return []string{
		filepath.Join(home, ".config", "StardewValley", "Saves"), // Steam nativa (e GOG)
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", // Steam instalada via Flatpak
			".config", "StardewValley", "Saves"),
		filepath.Join(home, ".local", "share", "Steam", "steamapps", "compatdata", // Versão Windows rodando via Proton
			"413150", "pfx", "drive_c", "users", "steamuser",
			"AppData", "Roaming", "StardewValley", "Saves"),
	}
}

func FindSavedFile() string {
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return candidates[0]
}
