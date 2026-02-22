package coder

func Encrypt_reverse(message string) string {
	result := ""

	for _,v := range message{
		if v<='z'&& v>='a'{
			result+=string('a'+('z'-v))
			continue
		}
		if v<='Z'&& v>='A'{
			result+=string('A'+('Z'-v))
			continue
		}
		result+=string(v)
	}
	return result
}
func Decrypt_reverse(message string) string {
	result := Encrypt_reverse(message)
	
	return result
}
