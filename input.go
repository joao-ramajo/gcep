package main

import (
	"fmt"
)


func userInput() string {
	var cep string

	fmt.Println("Bem vindo ao GCep um wrapper da api da ViaCep feito em Golang !")

	fmt.Print("Informe o CEP que deseja consultar: ")
	fmt.Scanln(&cep)

	return cep
}