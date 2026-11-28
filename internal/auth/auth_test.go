package auth

import (
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, "correct-horse") {
		t.Error("correct password was rejected")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Error("wrong password was accepted")
	}
}
func TestJWT_RoundTrip(t *testing.T) {
	tok, err := GenerateJWT(42, "secret")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := ValidateJWT(tok, "secret")
	if err != nil { //  check if the token is signed nicely
		t.Fatal(err)
	}
	if uid != 42 { // 		if the uid returned is not the ID we provided
		t.Errorf("userID = %d, want 42", uid)
	}
}
