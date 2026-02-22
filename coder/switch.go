package coder

import (
	"strconv"
)

/* func Encrypt_switch(message string) string {
	var result strings.Builder
	for _, c := range message {
		if c >= 'A' && c <= 'Z' {
			value := int(c-'A') + 101
			result.WriteString(strconv.Itoa(value))
			continue
		}

		if c >= 'a' && c <= 'z' {
			value := int(c-'a') + 201
			result.WriteString(strconv.Itoa(value))
			continue
		}

		if c >= '0' && c <= '9' {
			result.WriteString("z")
			result.WriteByte(byte('a' + (c - '0')))
			continue
		}
		result .WriteRune(c)
	}
	return result.String()
}

func Decrypt_switch(message string) string {
var result strings.Builder
	for i := 0; i < len(message); {
		if message[i] == 'z' && i + 1 < len(message) {
			digit := message[i+1] - 'a'
			if digit >= 0 && digit <= 9 {
				result.WriteByte('0' + digit)
				i += 2
				continue
			}
		}

		if i+2 < len(message) {
			part := message[i : i+3]
			num, err := strconv.Atoi(part)
			if err == nil {
				if num >= 101 && num <= 126 {
					result.WriteByte(byte('A' + (num - 101)))
					i += 3
					continue
				}
				if num >= 201 && num <= 226 {
					result.WriteByte(byte('A' + (num - 201)))
					i += 3
					continue
				}
			}

		}
		result.WriteByte(message[i])
		i++
	}
	return result.String()
} */


func Encrypt_switch(message string) string {
	result := ""
	for _, c := range message {
		if c >= 'A' && c <= 'Z' {
			value := int(c-'A')
			if value < 10 {
				result += "#0"
			} else {
				result += "#"
			}
			result += strconv.Itoa(value)
			continue
		}

		if c >= 'a' && c <= 'z' {
			value := int(c-'a') + 26
			if value < 10 {
				result += "#0"
			} else {
				result += "#"
			}
			result += strconv.Itoa(value)
			continue
		} 
		
		if c >= '0' && c <= '9' {
			value := int(c - '0') + 52
			result += "#"
			result += strconv.Itoa(value)
			continue
		} 
		result += string(c)
	}
	return result
}

func Decrypt_switch(message string) string {	
	result := ""
	for i := 0; i < len(message); {
		if message[i] == '#' && i+2 < len(message){
			part := message[i+1 : i+3]
			num, err := strconv.Atoi(part)
			if err == nil {
				if num >= 0 && num <= 25 {
					result += string(rune('A' + num))
					i += 3
					continue
				}
				if num >= 26 && num <= 51 {
					result += string(rune('a' + (num - 26)))
					i += 3
					continue
				}
				if num >= 52 && num <= 61 {
					result += string(rune('0' + (num - 52)))
					i += 3
					continue
				}
			}
		}
		result += string(message[i])
		i++
	}
	return result
}