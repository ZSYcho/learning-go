package user

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, World!\n"))
}

func EchoHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	w.Write(body)
}

func TestHandler(t *testing.T) {
	rr := httptest.NewRecorder()                // It is such ResponseWriter, technically in the history
	req := httptest.NewRequest("Get", "/", nil) // create a new request

	Handler(rr, req)
	// after you made a call, your writer has been populated with the writing information: body, redirect or whatever

	assert.Equal(t, 200, rr.Code)
	body, err := io.ReadAll(rr.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello, World!\n", string(body))
}

func TestEchoHandler(t *testing.T) {
	rr := httptest.NewRecorder() // ResponseWriter
	reqBody := bytes.NewBufferString("echo body payload")
	req := httptest.NewRequest("Get", "/", reqBody)

	EchoHandler(rr, req)

	assert.Equal(t, 200, rr.Code)
	body, err := io.ReadAll(rr.Body)
	assert.Nil(t, err)
	assert.Equal(t, "echo body payload", string(body))
}
