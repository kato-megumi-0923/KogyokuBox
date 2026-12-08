package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestCatalogColumnsFollowAutoFill(t *testing.T) {
	cases := []struct {
		avail float32
		want  int
	}{
		{360, 1},
		{700, 3},
		{1188, 6},
		{1448, 7},
		{1758, 9},
	}
	for _, tc := range cases {
		if got := catalogColumns(tc.avail); got != tc.want {
			t.Errorf("catalogColumns(%v) = %d, want %d", tc.avail, got, tc.want)
		}
	}
}

func TestCardElementBadgeMixesTintWithWhite(t *testing.T) {
	got := tintOnWhite(s.Hex("#dfeaf1"))
	want := s.RGB(238, 244, 248)
	if got != want {
		t.Errorf("tintOnWhite(#dfeaf1) = %#v, want %#v", got, want)
	}
}
