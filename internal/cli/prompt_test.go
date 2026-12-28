package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
)

type failingWriter struct{ remaining int }

func (w *failingWriter) Write(p []byte) (int, error) {
	if w.remaining == 0 {
		return 0, errors.New("closed")
	}
	w.remaining--
	return len(p), nil
}

func TestHiddenPromptsNameTheStepThatFailed(t *testing.T) {
	previousTerminal, previousReadPassword := isTerminal, readPassword
	t.Cleanup(func() { isTerminal, readPassword = previousTerminal, previousReadPassword })
	isTerminal = func(int) bool { return true }

	readErr := errors.New("interrupted")
	tests := []struct {
		prompt  func(*os.File, io.Writer) (string, error)
		out     io.Writer
		readErr error
		want    string
	}{
		{promptAPIKeyFromTerminal, &failingWriter{}, nil, "internal: write API-key prompt"},
		{promptAPIKeyFromTerminal, &failingWriter{remaining: 1}, nil, "internal: write API-key prompt"},
		{promptAPIKeyFromTerminal, new(bytes.Buffer), readErr, "internal: read API key"},
		{promptWlanPasswordFromTerminal, &failingWriter{}, nil, "internal: write WLAN password prompt"},
		{promptWlanPasswordFromTerminal, &failingWriter{remaining: 1}, nil, "internal: write WLAN password prompt"},
		{promptWlanPasswordFromTerminal, new(bytes.Buffer), readErr, "internal: read WLAN password"},
	}
	for i, tt := range tests {
		readPassword = func(int) ([]byte, error) { return []byte("synthetic-secret"), tt.readErr }
		if secret, err := tt.prompt(os.Stdin, tt.out); err == nil || err.Error() != tt.want || secret != "" {
			t.Errorf("case %d: secret returned = %t, error = %v, want %q", i, secret != "", err, tt.want)
		}
	}
}
