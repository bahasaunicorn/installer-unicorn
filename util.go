package main

import (
	"fmt"
	"io"
)

func ioReadAllLimit(r io.Reader, batas int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, batas+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > batas {
		return nil, fmt.Errorf("respons melewati batas ukuran")
	}
	return b, nil
}
