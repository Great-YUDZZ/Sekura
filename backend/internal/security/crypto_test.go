package security

import "testing"

func TestSecretBoxRoundTripAndTamper(t *testing.T) {
	box := NewSecretBox("sekura-test-master-secret-32-chars")
	orig := "AIzaSyD-TestKey-9876543210"

	enc, err := box.Encrypt(orig)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if enc == "" || enc == orig {
		t.Fatalf("expected opaque ciphertext, got %q", enc)
	}

	dec, err := box.Decrypt(enc)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if dec != orig {
		t.Fatalf("expected %q, got %q", orig, dec)
	}

	// Wrong key must fail authentication tag verification.
	wrongBox := NewSecretBox("different-secret")
	if _, err := wrongBox.Decrypt(enc); err == nil {
		t.Fatalf("expected decryption with wrong key to fail")
	}
}

func TestMaskSecret(t *testing.T) {
	if got := MaskSecret(""); got != "" {
		t.Fatalf("expected empty mask, got %q", got)
	}
	if got := MaskSecret("abc"); got != "****" {
		t.Fatalf("expected **** for short secret, got %q", got)
	}
	if got := MaskSecret("AIzaSyD-1234"); got != "********1234" {
		t.Fatalf("expected ********1234, got %q", got)
	}
}
