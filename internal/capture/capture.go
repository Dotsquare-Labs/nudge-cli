package capture

import (
	"io"
)

const maxBytes = 50 * 1024 // 50 KB

// Stdin reads from r up to 50 KB and returns the captured string.
func Stdin(r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes))
	if err != nil {
		return "", err
	}
	return string(data), nil
}
