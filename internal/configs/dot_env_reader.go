package configs

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type DotEnvReader struct {
	path   string
	values map[string]string
}

func NewDotEnvReader(path string) EnvReader {
	return &DotEnvReader{
		path:   path,
		values: make(map[string]string),
	}
}

func (r *DotEnvReader) Load() error {
	file, err := os.Open(r.path)
	if err != nil {
		return fmt.Errorf("opening env file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	line := 0

	for scanner.Scan() {
		line++

		content := strings.TrimSpace(scanner.Text())

		if content == "" || strings.HasPrefix(content, "#") {
			continue
		}

		key, value, found := strings.Cut(content, "=")
		if !found {
			return fmt.Errorf("invalid env syntax at line %d", line)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		if key == "" {
			return fmt.Errorf("empty env key at line %d", line)
		}

		value = strings.Trim(value, `"'`)

		r.values[key] = value
	}

	return scanner.Err()
}

func (r *DotEnvReader) Get(key string) (string, bool) {
	value, ok := r.values[key]
	return value, ok
}
