package input

import ("bufio"
		"os"
		"fmt"
		"strings"
		)

		func GetInput () (toEncrypt bool, encoding string, message string) {
			reader := bufio.NewReader(os.Stdin)
			for {
				fmt.Print("Select operation (1/2):")
				fmt.Print("1. Encrypt.")
				fmt.Print("2. Decrypt.")
				fmt.Print(">")
				input, _ := reader.ReadString('\n')
				input = strings.TrimSpace(input)
				switch input {
					case "1", "Encrypt":
						toEncrypt = true
					break
					case "2", "Decrypt":
						toEncrypt = false
					break
					default:
						fmt.Println("error")
					continue
				}
				break
			}

			for {
				fmt.Print("Select cypher (1/3):")
				fmt.Print("1. ROT13.")
				fmt.Print("2. Reverse.")
				fmt.Print("3. Swich.")
				fmt.Print(">")
				input, _ := reader.ReadString('\n')
				input = strings.TrimSpace(input)
				switch input {
					case "1", "ROT13":
						encoding = "rot13"
					break
					case "2", "Reverse":
						encoding = "reverse"
					break
					case "3", "Swich":
						encoding = "swich"
					default:
						fmt.Println("error")
					continue
				}
				break
			}

			for {
				fmt.Print("Enter the message:")
				fmt.Print(">")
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