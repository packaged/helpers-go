package helpers

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
)

// ErrNotAPrivateKey is input that holds no private key in a supported form.
var ErrNotAPrivateKey = errors.New("not a PEM or DER private key")

// ErrNotRSAPrivateKey is a private key that is not an RSA key.
var ErrNotRSAPrivateKey = errors.New("private key is not an RSA key")

// ParsePrivateKey parses a private key from a PEM block, which may have text around it,
// or from binary DER. The key may be PKCS#1 (RSA), PKCS#8 (RSA, ECDSA, Ed25519) or SEC 1
// (EC). Encrypted keys are not supported.
func ParsePrivateKey(input []byte) (crypto.PrivateKey, error) {
	if key, ok := parseKey(input); ok {
		return key, nil
	}
	return nil, ErrNotAPrivateKey
}

// ParseRSAPrivateKey parses a private key as ParsePrivateKey does, and requires it to be
// an RSA key.
func ParseRSAPrivateKey(input []byte) (*rsa.PrivateKey, error) {
	key, err := ParsePrivateKey(input)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%w: %T", ErrNotRSAPrivateKey, key)
	}
	return rsaKey, nil
}

// parseKey parses b as a PEM block holding a private key, or failing that as DER.
func parseKey(b []byte) (crypto.PrivateKey, bool) {
	// pem.Decode needs BEGIN at the start of a line, so drop any indent before it.
	if block, _ := pem.Decode(bytes.TrimSpace(b)); block != nil {
		return parseDER(block.Bytes)
	}
	return parseDER(trimDERPadding(b))
}

// trimDERPadding removes whitespace around a DER value. The value's own length says where
// it ends, because its last byte can be one that looks like whitespace.
func trimDERPadding(b []byte) []byte {
	b = bytes.TrimLeft(b, "\t\n\v\f\r ")
	var value asn1.RawValue
	rest, err := asn1.Unmarshal(b, &value)
	if err != nil || len(bytes.TrimSpace(rest)) > 0 {
		return b
	}
	return value.FullBytes
}

// parseDER parses a DER private key in PKCS#1, PKCS#8 or SEC 1 form.
func parseDER(der []byte) (crypto.PrivateKey, bool) {
	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, true
	}
	if key, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		return key, true
	}
	if key, err := x509.ParseECPrivateKey(der); err == nil {
		return key, true
	}
	return nil, false
}
