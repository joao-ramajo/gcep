package main

import (
	"errors"
	"regexp"
	"strings"
)

func validateFormat(input string) error {
	match, _ := regexp.MatchString("^[a-zA-Z]*$", input)

	if match == true {
		return errors.New("O CEP não pode conter letras")
	}

	var inputLength int = len(input)

	if inputLength != 9 {
		return errors.New("O CEP informado não possui 9 caraceteres")
	}

	var characters []string = strings.Split(input, "")

	if !strings.EqualFold("-", characters[5]) {
		return errors.New("Formato inválido")
	}

	return nil
}
