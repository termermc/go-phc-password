package main

import (
	phc "pkg.termer.net/phc-password"
)

func main() {
	hash, err := phc.HashPassword("abc123_bad_password")
	if err != nil {
		panic(err)
	}

	println(hash)
}
