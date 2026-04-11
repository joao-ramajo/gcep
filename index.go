package main

func main() {
	cep := userInput()

	err := validateFormat(cep)

	if errorHandler(err) {
		return
	}

	data, err := SearchCepInfo(cep)

	if errorHandler(err) {
		return
	}

	resultOutput(data)
}

