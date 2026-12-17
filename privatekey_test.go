package helpers

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"testing"
)

func testRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func testECKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func mustPKCS8(t *testing.T, key any) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func pemOf(blockType string, der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: der})
}

func TestParsePrivateKeyAcceptsEveryForm(t *testing.T) {
	rsaKey := testRSAKey(t)
	ecKey := testECKey(t)
	_, edKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ecDER, err := x509.MarshalECPrivateKey(ecKey)
	if err != nil {
		t.Fatal(err)
	}

	type encoded struct {
		name  string
		der   []byte
		pemTy string
		want  func(any) bool
	}
	isRSA := func(k any) bool { r, ok := k.(*rsa.PrivateKey); return ok && r.Equal(rsaKey) }
	isEC := func(k any) bool { e, ok := k.(*ecdsa.PrivateKey); return ok && e.Equal(ecKey) }
	isEd := func(k any) bool { e, ok := k.(ed25519.PrivateKey); return ok && e.Equal(edKey) }

	for _, e := range []encoded{
		{"RSA PKCS#1", x509.MarshalPKCS1PrivateKey(rsaKey), "RSA PRIVATE KEY", isRSA},
		{"RSA PKCS#8", mustPKCS8(t, rsaKey), "PRIVATE KEY", isRSA},
		{"EC SEC 1", ecDER, "EC PRIVATE KEY", isEC},
		{"EC PKCS#8", mustPKCS8(t, ecKey), "PRIVATE KEY", isEC},
		{"Ed25519 PKCS#8", mustPKCS8(t, edKey), "PRIVATE KEY", isEd},
	} {
		forms := map[string][]byte{
			"PEM":                    pemOf(e.pemTy, e.der),
			"PEM with text around":   append(append([]byte("Key for the account updater:\n\n"), pemOf(e.pemTy, e.der)...), []byte("\n-- end\n")...),
			"PEM with blank padding": append([]byte("  \n"), append(pemOf(e.pemTy, e.der), []byte("\n\n")...)...),
			"PEM after spaces":       append([]byte("\n  "), pemOf(e.pemTy, e.der)...),
			"PEM after a tab":        append([]byte("\t"), pemOf(e.pemTy, e.der)...),
			"PEM then spaces":        append(bytes.TrimSpace(pemOf(e.pemTy, e.der)), "  "...),
			"DER":                    e.der,
		}
		for form, input := range forms {
			key, err := ParsePrivateKey(input)
			if err != nil {
				t.Errorf("%s as %s: %v", e.name, form, err)
				continue
			}
			if !e.want(key) {
				t.Errorf("%s as %s: parsed %T, not the original key", e.name, form, key)
			}
		}
	}
}

func TestParsePrivateKeyRefusesWhatIsNotAKey(t *testing.T) {
	cert := pemOf("CERTIFICATE", []byte("not a key"))
	for name, input := range map[string][]byte{
		"empty":                {},
		"whitespace":           []byte(" \n\t"),
		"text":                 []byte("invalid key"),
		"PEM of garbage":       pemOf("PRIVATE KEY", []byte("invalid")),
		"PEM certificate junk": cert,
		"random bytes":         {0x30, 0x82, 0x01, 0x02, 0xff, 0x00},
	} {
		key, err := ParsePrivateKey(input)
		if !errors.Is(err, ErrNotAPrivateKey) || key != nil {
			t.Errorf("%s: key %T, err %v; want ErrNotAPrivateKey", name, key, err)
		}
	}
}

func TestParseRSAPrivateKey(t *testing.T) {
	rsaKey := testRSAKey(t)

	key, err := ParseRSAPrivateKey(pemOf("PRIVATE KEY", mustPKCS8(t, rsaKey)))
	if err != nil || !key.Equal(rsaKey) {
		t.Fatalf("RSA key: %v", err)
	}

	_, err = ParseRSAPrivateKey(pemOf("PRIVATE KEY", mustPKCS8(t, testECKey(t))))
	if !errors.Is(err, ErrNotRSAPrivateKey) {
		t.Errorf("EC key: %v, want ErrNotRSAPrivateKey", err)
	}

	_, err = ParseRSAPrivateKey([]byte("invalid key"))
	if !errors.Is(err, ErrNotAPrivateKey) {
		t.Errorf("not a key: %v, want ErrNotAPrivateKey", err)
	}
}

// Base64 is how an application stores a key, not a key format, so unwrapping it is the
// caller's to do.
func TestParsePrivateKeyLeavesBase64ToTheCaller(t *testing.T) {
	rsaKey := testRSAKey(t)
	pemFile := pemOf("RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(rsaKey))
	for name, input := range map[string]string{
		"base64 of PEM": base64.StdEncoding.EncodeToString(pemFile),
		"base64 of DER": base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(rsaKey)),
	} {
		if _, err := ParsePrivateKey([]byte(input)); !errors.Is(err, ErrNotAPrivateKey) {
			t.Errorf("%s: %v, want ErrNotAPrivateKey", name, err)
		}
	}
}

// An Ed25519 PKCS#8 key ends with the last byte of its seed, so the seed sets
// the final byte of the DER.
func TestParsePrivateKeyKeepsDERBytesThatLookLikeWhitespace(t *testing.T) {
	for _, last := range []byte("\t\n\v\f\r ") {
		seed := make([]byte, ed25519.SeedSize)
		seed[len(seed)-1] = last
		want := ed25519.NewKeyFromSeed(seed)
		der := mustPKCS8(t, want)
		if der[len(der)-1] != last {
			t.Fatalf("DER ends with %#x, want %#x", der[len(der)-1], last)
		}

		for form, input := range map[string]string{
			"unpadded":         string(der),
			"trailing newline": string(der) + "\n",
			"padded":           " \r\n" + string(der) + "\r\n \n",
		} {
			key, err := ParsePrivateKey([]byte(input))
			if err != nil {
				t.Errorf("key ending %#x, %s: %v", last, form, err)
				continue
			}
			if got, ok := key.(ed25519.PrivateKey); !ok || !got.Equal(want) {
				t.Errorf("key ending %#x, %s: parsed %T, not the original key", last, form, key)
			}
		}
	}
}
