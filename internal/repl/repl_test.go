package repl

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestCleanInput(t *testing.T) {

	t.Run("Test white space before, in between and after", func (t *testing.T) {
		input := "   hello     world    "
		result := cleanInput(input)
		assert.Equal(t, []string{"hello", "world"}, result)
	})

	t.Run("Test uppercase", func (t *testing.T) {
		input := "HellO worlD"
		result := cleanInput(input)
		assert.Equal(t, []string{"hello", "world"}, result)
	})
}

