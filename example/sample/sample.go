package sample

import (
	"errors"
)

var ErrNotFound = errors.New("not found")

func Fetch(id int) error {
	var err error
	if id <= 0 {
		err = ErrNotFound
	}
	return err
}
