package backup

// SecretEncryptor is the encryption capability required by backup settings.
// The existing repository encryptor is passed through without wrapping or copying it.
type SecretEncryptor interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(ciphertext string) (string, error)
}
