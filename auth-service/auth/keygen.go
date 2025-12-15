package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
)

func EnsureRSAKeys(privatePath, publicPath string) error {

	// kalau sudah ada, skip
	if _, err := os.Stat(privatePath); err == nil {
		return nil
	}

	// generate RSA
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	// PRIVATE KEY
	privateFile, _ := os.Create(privatePath)
	pem.Encode(privateFile, &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})
	privateFile.Close()

	// PUBLIC KEY
	pubASN1, _ := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	publicFile, _ := os.Create(publicPath)
	pem.Encode(publicFile, &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubASN1,
	})
	publicFile.Close()

	return nil
}
