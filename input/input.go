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
					break
					case "2":
						toEncrypt = false
					break
					default:
						fmt.Println("error")
					continue
				}
				break
			}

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
					break
					case "2":
						encoding = "reverse"
					break
					case "3":
						encoding = "swich"
					default:
						fmt.Println("error")
					continue
				}
				break
			}

			for {
				fmt.Print("\nEnter the message:\n")
				input, _ := reader.ReadString('\n')
				input = strings.TrimSpace(input)
				if input == "" {
					fmt.Println("error")
					continue
				}
				message = input
				break
			}
			
			return
		}