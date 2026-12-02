package identity

import (
	json "encoding/json"
	errors "errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// Encrypt the whole credential document; retain only routing/expiry metadata and
// refresh-token presence needed by the existing bounded refresh candidate scan.
func EncodePrivateResourceCredentials(encryptor svc_contracts.SecretEncryptor, credentials map[string]any) (map[string]any, error) {
	if _, encoded := credentials[PrivateResourceCredentialsKey]; encoded {
		return svc_contracts.ShallowCopyMap(credentials), nil
	}
	if _, legacy := credentials[PrivateResourceCipherKey]; legacy {
		return svc_contracts.ShallowCopyMap(credentials), nil
	}
	if encryptor == nil {
		return nil, errors.New("private credential encryptor unavailable")
	}
	plain := svc_contracts.ShallowCopyMap(credentials)
	delete(plain, PrivateResourceStoredCredentialsKey)
	raw, err := json.Marshal(plain)
	if err != nil {
		return nil, err
	}
	ciphertext, err := encryptor.Encrypt(string(raw))
	if err != nil {
		return nil, err
	}
	out := map[string]any{PrivateResourceCredentialsKey: ciphertext}
	for _, key := range []string{"base_url", "account_mode", "api_protocol", "expires_at"} {
		if value, ok := plain[key]; ok {
			out[key] = value
		}
	}
	if value, ok := plain["refresh_token"].(string); ok && value != "" {
		out["refresh_token"] = "encrypted"
	}
	return out, nil
}

func DecodePrivateResourceCredentials(encryptor svc_contracts.SecretEncryptor, stored map[string]any) (map[string]any, error) {
	if encryptor == nil {
		return nil, svc_contracts.ErrResourceUnavailable
	}
	var plain map[string]any
	if ciphertext, ok := stored[PrivateResourceCredentialsKey].(string); ok {
		raw, err := encryptor.Decrypt(ciphertext)
		if err != nil || json.Unmarshal([]byte(raw), &plain) != nil {
			return nil, svc_contracts.ErrResourceUnavailable
		}
	} else if ciphertext, ok := stored[PrivateResourceCipherKey].(string); ok {
		key, err := encryptor.Decrypt(ciphertext)
		if err != nil {
			return nil, svc_contracts.ErrResourceUnavailable
		}
		plain = map[string]any{"api_key": key, "base_url": stored["base_url"]}
	} else {
		return nil, svc_contracts.ErrResourceUnavailable
	}
	if plain == nil {
		return nil, svc_contracts.ErrResourceUnavailable
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		return nil, err
	}
	plain[PrivateResourceStoredCredentialsKey] = string(raw)
	return plain, nil
}

// CAS predicates must compare the exact encrypted document originally read,
// rather than re-encrypting it with a new AES-GCM nonce.
func MarshalExpectedAccountCredentials(credentials map[string]any) ([]byte, error) {
	if stored, ok := credentials[PrivateResourceStoredCredentialsKey].(string); ok {
		return []byte(stored), nil
	}
	return json.Marshal(credentials)
}
