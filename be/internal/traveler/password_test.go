package traveler_test

import (
	"strings"
	"testing"

	"aitourguide/internal/traveler"
)

func TestHashPasswordUsesTheEncodedArgon2idFormatWithTheAgreedParameters(t *testing.T) {
	encoded := traveler.HashPassword("correct horse")
	parts := strings.Split(encoded, "$")
	// "", "argon2id", "v=19", "m=…,t=…,p=…", salt, hash
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=65536,t=3,p=1" {
		t.Fatalf("encoded = %q, want $argon2id$v=19$m=65536,t=3,p=1$salt$hash", encoded)
	}
	if parts[4] == "" || parts[5] == "" {
		t.Fatalf("encoded = %q, want a salt and a hash", encoded)
	}
}

func TestHashPasswordSaltsEveryHash(t *testing.T) {
	a := traveler.HashPassword("same")
	b := traveler.HashPassword("same")
	if a == b {
		t.Fatalf("two hashes of the same password are equal: %q", a)
	}
}

func TestVerifyPassword(t *testing.T) {
	encoded := traveler.HashPassword("correct horse")
	if ok, err := traveler.VerifyPassword(encoded, "correct horse"); err != nil || !ok {
		t.Fatalf("verify right password = %v, %v; want true", ok, err)
	}
	if ok, err := traveler.VerifyPassword(encoded, "wrong horse"); err != nil || ok {
		t.Fatalf("verify wrong password = %v, %v; want false", ok, err)
	}
}

func TestVerifyPasswordReadsTheParametersFromTheHash(t *testing.T) {
	// Made by argon2-cffi with m=8192,t=1,p=1, so raising the defaults later keeps old hashes working.
	const old = "$argon2id$v=19$m=8192,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$gr2igq8kIMaGG2q4HuAOXTQvjon0oR+6cq80E334fGQ"
	if ok, err := traveler.VerifyPassword(old, "password"); err != nil || !ok {
		t.Fatalf("verify = %v, %v; want true", ok, err)
	}
}

func TestVerifyPasswordRejectsAMalformedHash(t *testing.T) {
	for _, encoded := range []string{"", "plain", "$argon2i$v=19$m=8192,t=1,p=1$c2FsdA$aGFzaA", "$argon2id$v=19$m=x$c2FsdA$aGFzaA"} {
		if _, err := traveler.VerifyPassword(encoded, "password"); err == nil {
			t.Errorf("verify %q: no error, want one", encoded)
		}
	}
}
