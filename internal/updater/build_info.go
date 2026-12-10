package updater

// BuildInfo 由 build.ps1 在编译前写入 assets/data/version.json，包含版本号、
// 构建日期与 UTC 构建时间。
type BuildInfo struct {
	Version string `json:"version"`
	Build   string `json:"build"`
	BuiltAt string `json:"builtAt"`
	Display string `json:"display"`
}

// SetBuildInfo makes the running executable's version visible to the updater.
func SetBuildInfo(build BuildInfo) {
	currentBuild = build
}
