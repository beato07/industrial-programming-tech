package stringsx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClip(t *testing.T) {
	tests := []struct {
		name string
		s    string
		max  int
		want string
	}{
		{name: "пустая строка", s: "", max: 5, want: ""},
		{name: "max равен 0", s: "golang", max: 0, want: ""},
		{name: "max меньше 0", s: "golang", max: -3, want: ""},
		{name: "max равен длине", s: "golang", max: 6, want: "golang"},
		{name: "max больше длины", s: "go", max: 10, want: "go"},
		{name: "обрезание посередине", s: "abcdef", max: 3, want: "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Clip(tt.s, tt.max)
			assert.Equal(t, tt.want, got)
		})
	}
}
