// Package myproject greets people. Replace this example with your library.
package myproject

import (
	"errors"
	"strings"
)

// ErrEmptyName is returned when there is nobody to greet.
var ErrEmptyName = errors.New("myproject: the name is empty")

// Greet returns a greeting for name, without the spaces around it.
func Greet(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrEmptyName
	}
	return "Hello, " + name + "!", nil
}
