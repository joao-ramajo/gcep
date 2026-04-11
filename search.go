package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"fmt"
)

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

func SearchCepInfo(cep string) (data ViaCepData, err error) {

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
