package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	password := "123456"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	fmt.Printf("Hash for '123456': %s\n", string(hash))

	seededHash := "$2a$10$5NME0QubezNllOTaDOZ.mOsTYh6Wd1fH3IwKfw39Dlir9fPPspMHq"
	err := bcrypt.CompareHashAndPassword([]byte(seededHash), []byte(password))
	if err != nil {
		fmt.Printf("Seeded hash does NOT match '123456': %v\n", err)
	} else {
		fmt.Println("Seeded hash matches '123456'!")
	}
}
