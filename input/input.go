package input

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func GetInput () (toEncrypt bool, encoding string, message string) {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\nSelect operation (1/2):")
		fmt.Println("1. Encrypt.")
		fmt.Println("2. Decrypt.")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		switch input {
			case "1":
				toEncrypt = true
			case "2":
				toEncrypt = false
			default:
				fmt.Println("\n\033[31mInvalid input. Please enter a valid option (1 or 2) and try again.\033[0m")
				continue
			}
		break
	}

<<<<<<< HEAD
	for {
		fmt.Println("\nSelect cypher (1/3):")
		fmt.Println("1. ROT13.")
		fmt.Println("2. Reverse.")
		fmt.Println("3. Switch.")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		switch input {
			case "1":
				encoding = "rot13"
			case "2":
				encoding = "reverse"
			case "3":
				encoding = "switch"
			default:
				fmt.Println("\n\033[31mInvalid input. Please enter a valid option (1, 2, or 3) and try again.\033[0m")
				continue
		}
		break
	}
=======
			for {
				fmt.Println("Select cypher (1/3):")
				fmt.Println("1. ROT13.")
				fmt.Println("2. Reverse.")
				fmt.Println("3. Switch.")
				input, _ := reader.ReadString('\n')
				input = strings.TrimSpace(input)
				switch input {
					case "1":
						encoding = "rot13"
					break
					case "2":
						encoding = "reverse"
					break
					case "3":
						encoding = "switch"
					default:
						fmt.Println("\n\033[31mInvalid input. Please enter a valid option (1, 2, or 3) and try again.\033[0m")
					continue
				}
				break
			}
>>>>>>> 12b12cc (	modified:   coder/reverse.go)

	for {
		fmt.Println("Enter the message:")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if input == "" {
			fmt.Println("\n\033[31mYou should enter code text\033[0m")
			continue
		}
		message = input
		break
	}
	return
}