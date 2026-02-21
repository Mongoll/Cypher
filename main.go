package main

import "fmt"
import "myproject/input"

func main()  {
	fmt.Println("Welcome to Encriyption CLI!")

	toEncrypt, encoding, message := input.GetInput()

	var result string

	swich encoding {
		case "rot13" :
			if toEncrypt {
				result = Encrypt_rot13(message)
			} else {
				result = Decrypt_rot13(message)
			}

		case "reverse" :
			if toEncrypt {
				result = Encrypt_reverse(message)
			} else {
				result = Decrypt_reverse(message)
			}
		
		case "swich" : 
			if toEncrypt {
				result = Encrypt_swich(message)
			} else {
				result = Decrypt_swich(message)
			}
	}
	fmt.Println("Result:")
	fmt.Println(result)
}