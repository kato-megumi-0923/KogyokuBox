package app

import "testing"

func TestNativeDataImagePath(t *testing.T) {
	const craftImage = "data/craft/1000001.webp"
	const itemIcon = "data/icons/tex_icon_currency_gold.webp"

	cases := map[string]string{
		"":                           "",
		"/" + craftImage:             craftImage,
		"web/" + craftImage:          craftImage,
		craftImage:                   craftImage,
		"tex_icon_currency_gold.png": itemIcon,
		"/data/missing.webp":         "",
	}
	for input, want := range cases {
		if got := nativeDataImagePath(input); got != want {
			t.Errorf("nativeDataImagePath(%q) = %q, want %q", input, got, want)
		}
	}
}
