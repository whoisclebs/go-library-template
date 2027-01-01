package myproject_test

import (
	"errors"
	"fmt"
	"testing"

	myproject "github.com/whoisclebs/go-library-template"
)

func ExampleGreet() {
	greeting, err := myproject.Greet("Ada")
	if err != nil {
		panic(err)
	}
	fmt.Println(greeting)
	// Output: Hello, Ada!
}

func TestGreetTrimsSpaces(t *testing.T) {
	got, err := myproject.Greet("  Ada ")
	if err != nil || got != "Hello, Ada!" {
		t.Fatalf("Greet = %q, %v", got, err)
	}
}

func TestGreetRejectsEmptyName(t *testing.T) {
	if _, err := myproject.Greet(" "); !errors.Is(err, myproject.ErrEmptyName) {
		t.Fatalf("err = %v, want ErrEmptyName", err)
	}
}
