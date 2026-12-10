package app

import "kogyokubox/internal/config"

type UserSettings = config.UserSettings
type SettingsService = config.SettingsService

func configRoot() string {
	return config.ConfigRoot()
}

func appDataFile(name string) (string, error) {
	return config.AppDataFile(name)
}

func readAppData(name string) ([]byte, error) {
	return config.ReadAppData(name)
}
