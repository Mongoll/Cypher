package main

import "fmt"

func main()  {
	fmt.Println("Welcome to Encriyption CLI!")

	toEncrypt, encoding, message := input.GetInput()

	var result string

	swich encoding {
		case "root13" :
			if toEncrypt {
				result = 
			} else {
				result =
			}

		case "reverse" :
			if toEncrypt {
				result = 
			} else {
				result =
			}
		
		case "swich" : 
			if toEncrypt {
				result =
			} else {
				result =
			}
	}
	fmt.Println("Result:")
	fmt.Println(result)
}