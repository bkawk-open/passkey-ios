package main

import (
	"github.com/go-webauthn/webauthn/webauthn"
)

func newWebAuthn() (*webauthn.WebAuthn, error) {
	return webauthn.New(&webauthn.Config{
		RPID:          "passkey-ios.bkawk.com",
		RPDisplayName: "Passkey iOS",
		RPOrigins:     []string{"https://passkey-ios.bkawk.com"},
	})
}
