//go:build !windows

// Fora do Windows: só sobe o servidor e mostra o endereço (útil para testar no navegador).
package main

import "fmt"

func main() {
	url, err := startServer()
	if err != nil {
		panic(err)
	}
	fmt.Println(url)
	select {}
}
