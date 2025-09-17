package utils

import gonanoid "github.com/matoous/go-nanoid/v2"

func GenerateId() string {
	id, err := gonanoid.New(14)
	if err != nil {
		return ""
	}
	return id
}
