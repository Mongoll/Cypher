Cypher Tool (Go CLI Application)
📌 Description

Cypher Tool is a command-line application written in Go that allows users to encrypt and decrypt messages using different encryption techniques.

The program:

Greets the user

Lets the user choose an operation (Encrypt or Decrypt)

Lets the user choose the encryption type

Prompts the user to enter a message

Outputs the processed result

Validates user input (trims whitespace and keeps prompting until valid input is provided)

Leaves non-alphabet characters unchanged (except for the switch cipher which encodes letters and digits)

🚀 How to Run

Make sure you have Go installed.

go run main.go
🛠 Usage Example
```
Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt.
2. Decrypt.
> 1

Select cypher (1/3):
1. ROT13.
2. Reverse.
3. Switch.
> 1

Enter the message:
> Hello World!

Result:
Uryyb Jbeyq!
```
🔑 Supported Ciphers

1️⃣ ROT13

ROT13 is a Caesar cipher that shifts each letter by 13 positions in the alphabet.

A → N

B → O

a → n

b → o

Applying ROT13 twice returns the original text.

Example:
```
Input:  Hello
Output: Uryyb
```
Non-alphabet characters remain unchanged.

2️⃣ Reverse Cipher (Atbash-style)

This cipher reverses the alphabet:

A ↔ Z

B ↔ Y

a ↔ z

b ↔ y

Each letter is replaced by its opposite in the alphabet.

Example:
```
Input:  Hello
Output: Svool
```
Non-alphabet characters remain unchanged.

3️⃣ Switch Cipher (Custom Encoding)

The Switch cipher converts characters into numeric codes prefixed with #.

Encoding rules:

A-Z → #00 - #25

a-z → #26 - #51

0-9 → #52 - #61

Example:
```
Input:  Ab1
Output: #00#27#53
```
When decrypting, the program converts these codes back to their original characters.

✅ Input Validation Rules

All user input is trimmed (leading and trailing whitespace removed).

If the user enters an invalid option, the program keeps prompting until valid input is provided.

Empty messages are not accepted.

Non-alphabet characters remain unchanged (except in Switch cipher where digits are encoded).

📂 Project Structure
```
.
|-- go.mod           // Go module definition
|-- main.go          // Application entry point
|-- input/
|   |-- input.go     // User input handling and validation
|-- coder/
    |-- rot13.go
    |-- reverse.go
    |-- switch.go
```

🎯 Features Summary

Interactive CLI interface

Multiple encryption methods

Input validation loop

Clean modular structure

Preserves non-alphabet characters

Written in Go