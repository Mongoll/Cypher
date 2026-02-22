package main

import (
	"fmt"
	"myproject/coder"
	"myproject/input"
)

func main()  {
	fmt.Println("Welcome to the Cypher Tool!")

	toEncrypt, encoding, message := input.GetInput()

	var result string

	switch encoding {
		case "rot13" :
			if toEncrypt {
				result = coder.Encrypt_rot13(message)
			} else {
				result = coder.Decrypt_rot13(message)
			}

		case "reverse" :
			if toEncrypt {
				result = coder.Encrypt_reverse(message)
			} else {
				result = coder.Encrypt_reverse(message)
			}
		
		case "switch" : 
			if toEncrypt {
				result = coder.Encrypt_switch(message)
			} else {
				result = coder.Decrypt_switch(message)
			}
	}
	fmt.Println("\nResult:")
	fmt.Println(result)
}