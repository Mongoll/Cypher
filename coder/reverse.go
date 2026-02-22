package coder

func Encrypt_reverse(message string) string {
	result := ""

	for _,v := range message{
		r:=rune(v)
		if r<='z'&& r>='a'{
			result+=string('a'+('z'-r))
			continue
		}
		if r<='Z'&& r>='A'{
			result+=string('A'+('Z'-r))
			continue
		}
		result+=string(r)
	}
	return result
}
func Decrypt_reverse(message string) string {
	result := Encrypt_reverse(message)
	
	return result
}