package app

import "kogyokubox/internal/plugin"

type PetLibrary = plugin.PetLibrary
type PetSnapshot = plugin.PetSnapshot
type PetSourceStat = plugin.PetSourceStat
type DataSourceService = plugin.DataSourceService
type DataSourceStatus = plugin.DataSourceStatus

func readPetConfig() (string, error) {
	return plugin.ReadPetConfig()
}

func writePetConfig(path string) error {
	return plugin.WritePetConfig(path)
}

func savePetCacheAsync(path string, modified, size int64, raw []byte) {
	plugin.SavePetCacheAsync(path, modified, size, raw)
}

func probeDataSource(apply bool) (DataSourceStatus, error) {
	return plugin.ProbeDataSource(apply)
}
