package main

import (
	"errors"
	"io"
	"testing"
)

type writerToFunc func(io.Writer) (int64, error)

func (f writerToFunc) WriteTo(w io.Writer) (int64, error) {
	return f(w)
}

func TestRenderWriterToError(t *testing.T) {
	writeErr := errors.New("could not finish rendering")
	src := writerToFunc(func(w io.Writer) (int64, error) {
		n, err := io.WriteString(w, "<p>partial")
		if err != nil {
			return int64(n), err
		}
		return int64(n), writeErr
	})

	result := Any(MIMETypeHTML, src)
	if got := result.Data["evalue"]; got != writeErr.Error() {
		t.Errorf("rendering error = %v, want %q", got, writeErr)
	}
	if _, ok := result.Data[MIMETypeHTML]; ok {
		t.Error("rendering returned partial HTML despite the write error")
	}
}
