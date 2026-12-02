package main

import (
	"fmt"

	phc "pkg.termer.net/phc-password"
)

func main() {
	const pass = ">implying_secure"

	defHash, err := phc.HashPasswordBcryptDefault(pass)
	if err != nil {
		panic(err)
	}

	fmt.Printf("bcrypt hash with default params: %s\n", defHash)

	const cost = 15
	costHash, err := phc.HashPasswordBcrypt(pass, cost)
	if err != nil {
		panic(err)
	}

	fmt.Printf("bcrypt hash with cost %d: %s\n", cost, costHash)
}
