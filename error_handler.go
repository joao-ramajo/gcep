package main

import "fmt"

func errorHandler(err error) bool {
	if err == nil {
		return false
	}

	fmt.Println("Houve um erro durante a execução do programa:", err)
	return true
}