package coder


func Encrypt_rot13(message string) string {
	result := ""
	for _, c := range message {
        if c >= 'A' && c <= 'Z' {
            c = (c-'A'+13)%26 + 'A'
        } else if c >= 'a' && c <= 'z' {
            c = (c-'a'+13)%26 + 'a'
        } else {
			
		}
        result += string(c)
    }
    return result
}

func Decrypt_rot13(message string) string {
    result := ""
	for _, c := range message {
        if c >= 'A' && c <= 'Z' {
            c = (c-'A'+13)%26 + 'A'
        } else if c >= 'a' && c <= 'z' {
            c = (c-'a'+13)%26 + 'a'
        } else {
			
		}
        result += string(c)
    }
    return result
}


