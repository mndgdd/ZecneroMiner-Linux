package main

import (
	"os"
	"time"
)

func devNull() *os.File {
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return nil
	}
	return f
}

var nowFunc = time.Now
