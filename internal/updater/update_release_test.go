package updater

import "testing"

func TestRollingReleaseAPIFallback(t *testing.T) {
	release := githubRelease{
		TagName: "rolling",
		Name:    "小玉工具箱 0.4.21 · 20261208",
		Body:    "# 更新日志\r\n\r\n## 0.4.21 · 20261208\r\n\r\n- 本次修复\r\n\r\n## 0.4.0 · 20261206\r\n\r\n- 旧版更新",
	}
	version := releaseVersion(release)
	if compareSemver(version, "0.4.20") <= 0 {
		t.Fatalf("滚动发布版本 %q 应高于已安装版本", version)
	}
	if notes := releaseNotes(release, version); notes != "- 本次修复" {
		t.Fatalf("滚动发布说明 = %q", notes)
	}
	if label := formatReleaseLabel(release, githubAsset{}); label != "0.4.21" {
		t.Fatalf("滚动发布版本标签 = %q", label)
	}

	release.Name = "小玉工具箱"
	if version := releaseVersion(release); version != "" {
		t.Fatalf("缺少版本的发布标题被解析为 %q", version)
	}

	legacy := githubRelease{TagName: "v0.4.0-20261206", Body: "- 旧版更新"}
	if version := releaseVersion(legacy); version != "0.4.0" || releaseNotes(legacy, version) != legacy.Body {
		t.Fatalf("旧发布的版本或说明解析错误: %q", version)
	}
}
