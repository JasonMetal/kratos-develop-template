package rsa

import "testing"

func TestGenerateKeyPairRoundTrip(t *testing.T) {
	priv, pub, err := GenerateKeyPair(2048)
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte("test-secret")
	cipher, err := Encrypt(plain, pub)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Decrypt(cipher, priv)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(plain) {
		t.Fatalf("want %q got %q", plain, out)
	}
}
