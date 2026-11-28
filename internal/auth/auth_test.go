package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt"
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
func TestJWT_WrongSecretRejected(t *testing.T) {
	tok, _ := GenerateJWT(1, "secret-a")
	if _, err := ValidateJWT(tok, "secret-b"); err == nil {
		t.Error("token validated with the wrong secret")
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
func TestJWT_ExpiredTimeRejected(t *testing.T) {
	claims := jwt.MapClaims{
		"user_id": 1,
		"exp":     time.Now().Add(-1 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Error(err)
	}
	if _, err := ValidateJWT(tokenString, "secret"); err == nil {
		t.Error("expired token accepted")
	}

}
