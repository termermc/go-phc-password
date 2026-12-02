package main

import (
	"fmt"

	phc "pkg.termer.net/phc-password"
)

func main() {
	const pass = "winn3r_uv_phc"

	defIdHash := phc.HashPasswordArgon2Default(phc.Argon2id, pass)

	fmt.Printf("argon2id hash with default params: %s\n", defIdHash)

	// More difficult parameters than normal.
	params := phc.Argon2Parameters{
		HashLen:     phc.DefaultArgon2Parameters.HashLen,
		SaltLen:     phc.DefaultArgon2Parameters.SaltLen,
		Time:        10,
		Memory:      65536 * 2, // 128MiB
		Parallelism: 12,
	}

	paramIdHash := phc.HashPasswordArgon2(phc.Argon2id, pass, params)

	fmt.Printf("argon2id hash with harder params: %s\n", paramIdHash)

	defIHash := phc.HashPasswordArgon2Default(phc.Argon2i, pass)

	fmt.Printf("argon2i hash with default params: %s\n", defIHash)

	paramIHash := phc.HashPasswordArgon2(phc.Argon2i, pass, params)

	fmt.Printf("argon2i hash with harder params: %s\n", paramIHash)
}
