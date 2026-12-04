package store

import "testing"

func TestBusinessScopedUserIDIsNotAPhoneNumber(t *testing.T) {
	for value, want := range map[string]bool{
		"US.13491208655302741918":     true,
		"CO.ENT.11815799212886844830": true,
		"5491112222333":               false,
		"+54 9 11 1222-2333":          false,
		"":                            false,
	} {
		if got := IsBusinessScopedUserID(value); got != want {
			t.Errorf("IsBusinessScopedUserID(%q) = %v, want %v", value, got, want)
		}
	}

	if WhatsAppUser("", "US.1") != "US.1" || WhatsAppUser("549", "US.1") != "549" {
		t.Error("the phone must win and the BSUID fill in only when it is missing")
	}
}
