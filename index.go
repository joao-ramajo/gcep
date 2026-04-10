package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

func main() {
	var cep string

	fmt.Println("Bem vindo ao GCep um wrapper da api da ViaCep feito em Golang !")

	fmt.Print("Informe o CEP que deseja consultar: ")
	fmt.Scan(&cep)

	err := validateFormat(cep)

	if err != nil {
		fmt.Println("Houve um erro durante a execução do programa: ", err)
		return
	}

	data, err := searchCepInfo(cep)

	if err != nil {
		fmt.Println("Houce um erro durante a execuçao do programa: ", err)
	}

	fmt.Println("Informações encontradas: ")

	fmt.Println(strings.Repeat("-", 20))
	fmt.Println("Rua: ", data.Logradouro)
	fmt.Println("Bairro: ", data.Bairro)
	fmt.Println("Cidade: ", data.Localidade)
	fmt.Println("Estado: ", data.Estado)
	fmt.Println(strings.Repeat("-", 20))

}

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

type ViaCepData struct {
	Cep         string
	Logradouro  string
	Complemento string
	Unidade     string
	Bairro      string
	Localidade  string
	Uf          string
	Estado      string
	Regiao      string
	Ibge        string
	Gia         string
	Ddd         string
	Siafi       string
}

func searchCepInfo(cep string) (data ViaCepData, err error) {

	rawCep := strings.Replace(cep, "-", "", 1)

	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", rawCep)

	res, err := http.Get(url)

	if err != nil {
		return ViaCepData{}, err
	}

	body, err := io.ReadAll(res.Body)

	res.Body.Close()

	via_cep_data := ViaCepData{}

	err = json.Unmarshal(body, &via_cep_data)

	return via_cep_data, nil
}
