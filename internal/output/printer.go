package output

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/umairzafar7152/certinfo/internal/certificate"
)

func PrintText(info *certificate.Info) {
	fmt.Printf("CID: %s\n", info.CID)
	fmt.Printf("DAID: %s\n", info.DAID)
	fmt.Printf("Issuer: %s\n", info.Issuer)
	fmt.Printf("Subject: %s\n", info.Subject)
	fmt.Printf("Serial Number: %s\n", info.SerialNumber)
	fmt.Printf("Valid From: %s\n", info.NotBefore)
	fmt.Printf("Valid To: %s\n", info.NotAfter)
	fmt.Printf("Signature Algorithm: %s\n", info.SignatureAlgo)
	fmt.Printf("Public Key Algorithm: %s\n", info.PublicKeyAlgo)
	fmt.Printf("Is CA: %v\n", info.IsCA)
	fmt.Printf("SHA256 Fingerprint: %s\n", info.SHA256Fingerprint)
}

func PrintJSON(info *certificate.Info) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(info)
}
