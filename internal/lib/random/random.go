package random

import "github.com/google/uuid"

func NewRandomString() string {
	return uuid.NewString()
}
