package server

import (
	"fmt"
	"strings"
)

func calculateHash(clientCert, serverCert []byte) []byte {
	hash := make([]byte, 32) // SHA-256 hash size
	// Placeholder for actual hash calculation
	return hash
}

func displayHash(hash []byte) {
	fmt.Println("Certificate hash (SHA256):")
	for i := 0; i < len(hash); i += 8 {
		end := i + 8
		if end > len(hash) {
			end = len(hash)
		}
		fmt.Printf("%x\n", hash[i:end])
	}
}

func splitData(data string) []string {
	return strings.Split(data, "|||")
}
