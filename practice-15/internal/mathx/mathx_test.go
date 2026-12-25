package mathx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSum_Table(t *testing.T) {
	cases := []struct {
		name string
		a, b int
		want int
	}{
		{name: "положительные", a: 2, b: 3, want: 5},
		{name: "с отрицательным", a: 10, b: -5, want: 5},
		{name: "оба отрицательные", a: -4, b: -6, want: -10},
		{name: "нули", a: 0, b: 0, want: 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Sum(c.a, c.b)
			if got != c.want {
				t.Fatalf("Sum(%d,%d) = %d; want %d", c.a, c.b, got, c.want)
			}
		})
	}
}

func TestSum_Testify(t *testing.T) {
	assert.Equal(t, 5, Sum(2, 3))
	assert.Equal(t, 5, Sum(10, -5))
}

func TestDivide_OkAndError(t *testing.T) {
	t.Run("чистый testing", func(t *testing.T) {
		got, err := Divide(10, 2)
		if err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if got != 5 {
			t.Fatalf("Divide(10,2) = %d; want 5", got)
		}

		_, err = Divide(10, 0)
		if err == nil {
			t.Fatal("ожидалась ошибка деления на ноль")
		}
	})

	t.Run("testify", func(t *testing.T) {
		got, err := Divide(10, 2)
		require.NoError(t, err)
		assert.Equal(t, 5, got)

		_, err = Divide(10, 0)
		require.Error(t, err)
		assert.EqualError(t, err, "divide by zero")
	})
}

func TestMustDivide_Panics(t *testing.T) {
	assert.Equal(t, 5, MustDivide(10, 2))
	require.Panics(t, func() {
		_ = MustDivide(10, 0)
	})
}

func BenchmarkSum(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Sum(123, 456)
	}
}
