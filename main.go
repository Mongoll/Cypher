package main

import "fmt"
import "myproject/input"
import "myproject/coder"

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
				result = "e" // Encrypt_reverse(message)
			} else {
				result = "r"// Decrypt_reverse(message)
			}
		
		case "swich" : 
			if toEncrypt {
				result = "t" // Encrypt_swich(message)
			} else {
				result = "y" // Decrypt_swich(message)
			}
	}
	fmt.Println("Result:\n")
	fmt.Println(result)
}