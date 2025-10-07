package commands

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/pushtt/pokedex-with-go/internal/config"
	"github.com/pushtt/pokedex-with-go/internal/pokeapi"
	"github.com/pushtt/pokedex-with-go/internal/pokecache"
	"github.com/stretchr/testify/assert"
)


const interval = 5 * time.Second
var cache = pokecache.NewCache(interval)
var client = pokeapi.NewClient(cache)

var cfg = config.Config{
	Previous: nil,
	Next: nil,
	Cache: *cache,
	Client: client,
}

func TestCommandHep(t *testing.T) {
	t.Run("Test Help", func(t *testing.T) {
		// set stdout pipe
		originalStdOut := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		commandHelp(&cfg)

		w.Close()

		// reset stdout
		os.Stdout = originalStdOut

		// get whatever from the buffer
		var buf bytes.Buffer
		io.Copy(&buf, r)

		got := strings.TrimSpace(buf.String())

		assert.Contains(t, got, "map")
		assert.Contains(t, got, "mapb")
		assert.Contains(t, got, "help")
		assert.Contains(t, got, "exit")

	})
}
