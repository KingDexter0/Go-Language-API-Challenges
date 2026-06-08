package main

type SecureProfile struct {
	Email        string `json:"email"`
	RecoveryCode string `json:"-"`
	PhoneNumber  string `json:"phone_number,omitempty"`
}
