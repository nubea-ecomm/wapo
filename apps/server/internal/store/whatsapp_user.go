package store

import "regexp"

// businessScopedUserID matches Meta's business-scoped user IDs (BSUID), such
// as "US.13491208655302741918" or a parent ID like "US.ENT.11815799212886844830".
var businessScopedUserID = regexp.MustCompile(`^[A-Z]{2}\.[A-Z0-9.]+$`)

// IsBusinessScopedUserID reports whether a WhatsApp identity is a BSUID rather
// than a phone number. Meta omits the phone for users who adopted a username,
// so the BSUID is then the only way to identify and message them.
func IsBusinessScopedUserID(value string) bool {
	return businessScopedUserID.MatchString(value)
}

// WhatsAppUser returns the phone number Meta reported, or the BSUID when the
// phone is omitted.
func WhatsAppUser(phone, userID string) string {
	if phone != "" {
		return phone
	}

	return userID
}
