package test

import (
	"fmt"
	"testing"

	uuid "github.com/satori/go.uuid"
)

func TestGenerateUUID(t *testing.T) {
	// Creating UUID Version 4
	// panic on error

	fmt.Println(len(uuid.NewV4().String()))

}
