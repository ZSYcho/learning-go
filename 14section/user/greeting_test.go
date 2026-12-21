package user

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Greeting(prefix, name string) {
	fmt.Printf("Hello, %s %s!\n", prefix, name)
}

// two things we want to test in the function above
// 1. the output string is sequential
// 2. the output is on the standard io

func Greeting2(out io.Writer, prefix, name string) {
	out.Write([]byte(fmt.Sprintf("Hello, %s %s!\n", prefix, name)))
}

func TestGreeting(t *testing.T) {
	originalStdout := os.Stdout

	r, w, err := os.Pipe()
	assert.NoError(t, err)

	os.Stdout = w
	defer func() {
		os.Stdout = originalStdout
	}()

	Greeting("Mr.", "Kevin")
	w.Close()
	var buf strings.Builder
	_, err = io.Copy(&buf, r)
	assert.NoError(t, err)

	want := "Hello, Mr. Kevin!\n"
	got := buf.String()
	assert.Equal(t, want, got)
}

func TestGreeting2(t *testing.T) {

	var buf strings.Builder
	// *strings.Builder implements the io.writer
	Greeting2(&buf, "Mr.", "Kevin")

	want := "Hello, Mr. Kevin!\n"
	got := buf.String()
	assert.Equal(t, want, got)
}
