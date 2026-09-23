package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsZeroInt(t *testing.T) {
	assert.True(t, IsZero(0))
	assert.False(t, IsZero(1))
	assert.False(t, IsZero(-1))
}

func TestIsZeroString(t *testing.T) {
	assert.True(t, IsZero(""))
	assert.False(t, IsZero(" "))
	assert.False(t, IsZero("hello"))
}

func TestIsZeroBool(t *testing.T) {
	assert.True(t, IsZero(false))
	assert.False(t, IsZero(true))
}

func TestIsZeroFloat(t *testing.T) {
	assert.True(t, IsZero(0.0))
	assert.False(t, IsZero(0.1))
}

func TestIsZeroStruct(t *testing.T) {
	type point struct {
		X int
		Y int
	}

	assert.True(t, IsZero(point{}))
	assert.False(t, IsZero(point{X: 1}))
}

func TestIsZeroPointer(t *testing.T) {
	var nilPtr *int
	value := 5
	nonNilPtr := &value

	assert.True(t, IsZero(nilPtr))
	assert.False(t, IsZero(nonNilPtr))
}
