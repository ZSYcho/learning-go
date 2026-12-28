package user

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidUsername(t *testing.T) {

	assert.True(t, CheckUsername("test123"))

	//got := CheckUsername("test-admin")
	//if got != false {
	//	t.Errorf("got %t, want %t", got, false)
	//}
}

// TestInvalidUsernameTable table-driven test
func TestInvalidUsernameTable(t *testing.T) {

	testCases := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "too short", input: "test1", want: false},
		{name: "empty", input: "", want: false},
		{name: "contains admin", input: "admin user", want: false},
		{name: "valid", input: "great user", want: true},
	}

	for _, tc := range testCases {
		got := CheckUsername(tc.input)
		assert.Equal(t, tc.want, got, "got %v, want %v", got, tc.want)
	}
}

// TestInvalidUsernameTable table-driven test with sub-test
func TestInvalidUsernameTableWithSubTest(t *testing.T) {

	testCases := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "too short", input: "test1", want: false},
		{name: "empty", input: "", want: false},
		{name: "contains admin", input: "admin user", want: false},
		{name: "valid", input: "great user", want: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := CheckUsername(tc.input)
			assert.Equal(t, tc.want, got, "got %v, want %v", got, tc.want)
		})
	}
}

func TestLoginSuccess(t *testing.T) {
	err, ok := Login("testusername")
	assert.NoError(t, err)
	assert.True(t, ok)
}

func TestLoginFailure(t *testing.T) {
	err, ok := Login("1")
	assert.Error(t, err)
	assert.False(t, ok)
}
