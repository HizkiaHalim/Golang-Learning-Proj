package helper_manipulate

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

func Bcrypt(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func BcryptCheck(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func Base64Encoding(data string) string {
	encodedStr := base64.StdEncoding.EncodeToString([]byte(data))
	return encodedStr
}

func Base64Decoding(data string) (string, error) {
	decodedStr, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", errors.New("malformed input")
	}
	return string(decodedStr), nil
}

func SHA256(data string) string {
	generate := sha256.New()
	generate.Write([]byte(data))
	resp := hex.EncodeToString(generate.Sum(nil))
	return resp
}

func SHA512(data string) string {
	generate := sha512.New()
	generate.Write([]byte(data))
	resp := hex.EncodeToString(generate.Sum(nil))
	return resp
}
