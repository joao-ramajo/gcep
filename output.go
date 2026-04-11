package main

import (
	"fmt"
	"strings"
)

func resultOutput(data ViaCepData) {

	fmt.Println("Informações encontradas: ")

	fmt.Println(strings.Repeat("-", 20))
	fmt.Println("Rua: ", data.Logradouro)
	fmt.Println("Bairro: ", data.Bairro)
	fmt.Println("Cidade: ", data.Localidade)
	fmt.Println("Estado: ", data.Estado)
	fmt.Println(strings.Repeat("-", 20))
}