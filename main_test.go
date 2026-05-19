package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("normal size", func(t *testing.T) {
		data := generateRandomElements(100)
		require.Len(t, data, 100)
	})

	t.Run("zero size", func(t *testing.T) {
		data := generateRandomElements(0)
		require.Empty(t, data)
	})

	t.Run("negative size", func(t *testing.T) {
		data := generateRandomElements(-1)
		require.Empty(t, data)
	})
}

func TestMaximum(t *testing.T) {
	t.Run("normal slice", func(t *testing.T) {
		data := []int{1, 5, 3, 9, 2}
		assert.Equal(t, 9, maximum(data))
	})

	t.Run("single element", func(t *testing.T) {
		data := []int{42}
		assert.Equal(t, 42, maximum(data))
	})

	t.Run("empty slice", func(t *testing.T) {
		data := []int{}
		assert.Equal(t, 0, maximum(data))
	})

	t.Run("all equal", func(t *testing.T) {
		data := []int{5, 5, 5, 5}
		assert.Equal(t, 5, maximum(data))
	})
}
