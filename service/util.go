package service

import (
	guuid "github.com/google/uuid"
)

type UUID string

func (id UUID) Short() string {
	var idStr = string(id)
	if len(idStr) > 8 {
		return idStr[:8]
	} else {
		return idStr
	}
}

func RandomUUID() UUID {
	return UUID(guuid.New().String())
}

func RandomString() string {
	return guuid.New().String()
}