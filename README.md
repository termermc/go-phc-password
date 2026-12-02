# phc-password

Golang library that handles hashing and verifying [PHC](https://github.com/C2SP/C2SP/blob/main/phc-strings.md) and MCF
password strings.

Fully compatible with hashes produced by PHP's [password_hash](https://www.php.net/manual/en/function.password-hash.php) and all PHC-compliant argon2 libraries.

# Get It
```bash
go get pkg.termer.net/phc-password
```

# Supported Algorithms

The library supports the following algorithms:
 - Argon2id (default)
 - Argon2i
 - Bcrypt

At the time of writing, this covers all algorithms supported by PHP's [password_hash](https://www.php.net/manual/en/function.password-hash.php).
It can also properly handle PHP's `2y` bcrypt format.

# What is PHC?

From the [specification](https://github.com/C2SP/C2SP/blob/main/phc-strings.md):

> Password Hashing Competition (PHC) Strings are a storage format for password hashes which includes all the relevant
> parameters needed to identify the password hashing algorithm used to produce a given hash and verify it against a
> provided password.
> 
> PHC Strings look like traditional crypt(3) password strings (a.k.a. "Modular Crypt Format" or MCF) and begin with
> $<id>$.... They're effectively a more rigorously-defined subset of this traditional format, amenable to purely
> stack-based implementations for low-resource systems.
>
> The Argon2 password-based key derivation / password hashing function, the winner of the Password Hashing Competition,
> is the main notable example of a password hashing algorithm which uses PHC Strings as its serialization format.

# What is MCF?

Modular Crypt Format (MCF) is a *de-facto* standard for a password hash string format that was superseded by PHC.
The format includes the algorithm used, the parameters, the salt and the hash itself.
Due to the information the format contains, it's easy to just store the string in your database and let a library handle the rest.

It is implemented by several popular password hashing functions, including:
 - POSIX's [crypt](https://en.wikipedia.org/wiki/Crypt_(C))
 - PHP's [password_hash](https://www.php.net/manual/en/function.password-hash.php)

# Examples

Hash a password.

```go
package main

import (
	phc "pkg.termer.net/phc-password"
)

func main() {
	hash, err := phc.HashPassword("abc123_bad_password")
	if err != nil {
		panic(err)
	}
	
	println(hash) // $argon2id$v=19$m=65536,t=3,p=4$CWk8oanYEpzw8BtUkt/n6g$nzFamtDqeupREf7LOP+EJxz+KhYfz3Bg8pPrrE/LZVg
}
```

Verify a password, rehashing it if necessary.

```go
package main

import (
	"fmt"

	phc "pkg.termer.net/phc-password"
)

func main() {
	const pass = "123haha"
	// bcrypt hash from PHP password_hash
	const hash = "$2y$12$eEVXNKAl0njwd7RAPEQm8uJoj1DYTLt9FQhMdrP8tA3B1MY.ZfWGC"
	
	matches, rehash, err := phc.VerifyPassword(pass, hash)
	if err != nil {
		panic(err)
	}
	if !matches {
		panic("password didn't match")
	}
	
	if rehash {
		newHash, err := phc.HashPassword(pass)
		if err != nil {
			panic(err)
		}
		
		fmt.Printf("password hash was old, rehashed: %s\n", newHash)
	}
}
```

See the [example](example) directory for more.

# Dependencies

This library only depends on `golang.org/x/crypto` and `golang.org/x/sys` (transitively).
