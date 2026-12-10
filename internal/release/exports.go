package release

import "kogyokubox/internal/data"

type nativeEvolutionStep = data.NativeEvolutionStep
type nativePet = data.NativePet
type nativePetExport = data.NativePetExport
type nativePetGene = data.NativePetGene
type nativePetTalent = data.NativePetTalent

type ReleaseVerdict = releaseVerdict
type ReleaseReason = releaseReason

func DefaultReleaseConfig() ReleaseConfig {
	return defaultReleaseConfig()
}

func EvaluateRelease(pets []nativePet, data *nativePetExport, cfg ReleaseConfig) map[string]ReleaseVerdict {
	return evaluateRelease(pets, data, cfg)
}

func SetReleaseStarterFamilies(evolutions map[string][]nativeEvolutionStep) {
	setReleaseStarterFamilies(evolutions)
}

func PetTalentLaborID(talentID int64) int {
	return petTalentLaborID(talentID)
}

func ReleaseBoxExempt(name string, cfg ReleaseConfig) bool {
	return releaseBoxExempt(name, cfg)
}

func ReleaseConfigSummary(cfg ReleaseConfig, rankNames map[string]string) string {
	return releaseConfigSummary(cfg, rankNames)
}

func TrimFloat(value float64) string {
	return trimFloat(value)
}
