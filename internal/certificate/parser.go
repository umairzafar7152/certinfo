package certificate

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"time"
)

type Info struct {
	CID               string    `json:"cid"`
	DAID              string    `json:"daid"`
	Issuer            string    `json:"issuer"`
	Subject           string    `json:"subject"`
	SerialNumber      string    `json:"serial_number"`
	NotBefore         time.Time `json:"not_before"`
	NotAfter          time.Time `json:"not_after"`
	SignatureAlgo     string    `jsosn:"signature_algorithm"`
	PublicKeyAlgo     string    `json:"public_key_algorithm"`
	IsCA              bool      `json:"is_ca"`
	SHA256Fingerprint string    `json:"sha256_fingerprint"`
}

func Parse(certBytes []byte, daid, cid string) (*Info, error) {
	block, _ := pem.Decode(certBytes)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM certificate")
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}

	hash := sha256.Sum256(cert.Raw)

	return &Info{
		CID:               cid,
		DAID:              daid,
		Issuer:            cert.Issuer.String(),
		Subject:           cert.Subject.String(),
		SerialNumber:      cert.SerialNumber.String(),
		NotBefore:         cert.NotBefore,
		NotAfter:          cert.NotAfter,
		SignatureAlgo:     cert.SignatureAlgorithm.String(),
		PublicKeyAlgo:     cert.PublicKeyAlgorithm.String(),
		IsCA:              cert.IsCA,
		SHA256Fingerprint: hex.EncodeToString(hash[:]),
	}, nil
}
