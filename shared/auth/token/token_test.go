package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const publicKey = `-----BEGIN PUBLIC KEY-----
MIIBITANBgkqhkiG9w0BAQEFAAOCAQ4AMIIBCQKCAQBudrUNwDLgvL26lC+1MMzc
rWcelJA3Iru+0IJjYoV5B4jrAfeiaj33+QeLKEp5cgl/DgQFqeB5nxSUGDtIEpws
i9og1BHWXbQ5yK2AB7ACpIJ6uZ/Puo5EmTHXWPUACSAR2FttWmfGEfKuzcbEt5T1
SfKEqmvMQwjl1d4N1yVoAwjgNbxZ4k1kDSMI7rrzpAIceRXZgsDte4em0fFmAfep
Z7BWlWkymuNF8HjtzmXvgQGcKe5BXn5HaSz8+OvxkdUvTIpZrq0kbIJbvrkLbw9S
oGQMMNdKt7tSsH2CnkUq1GkHEopYxxK+J7YZsVaw4sq1DxghU24hDzH9d0HHGhDv
AgMBAAE=
-----END PUBLIC KEY-----`

func TestVerify(t *testing.T) {
	pubKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(publicKey))
	if err != nil {
		t.Fatalf("cannot parse public key: %v", err)
	}
	v := &JWTTokenVerifier{
		PublicKey: pubKey,
	}

	cases := []struct {
		name    string
		tkn     string
		now     time.Time
		want    string
		wantErr bool
	}{
		{
			name:    "valid_token",
			tkn:     "eyJhbGciOiJSUzUxMiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE1MTYyNDYyMjIsImlhdCI6MTUxNjIzOTAyMiwiaXNzIjoiY29vbGNhci9hdXRoIiwic3ViIjoiMTIzNDU2Nzg5MCJ9.I1OUYsSEySSM4RKWdC7DHG506wDN22G7tc46HPpQKlZ1TooBF7AwcZNYcXCLUy6TmLJA1N2Xi6mXc8t-XZ8SxLug7MW0ozzNiMLiJ-ojOf4aKVawgxzTcpToAbpmCgZsQHwHYbryO0vNA8-uP832HCpoy0WXJqZTneFuW_EMuv8pXT7ga7gG6PIvaSY7Cz_fH3ZtUWV7W8MwyGFsdi_cYRI7GwJuhJjJDWgCDD8UpPYfvwUEqNokt3Axiq7R8UKcnwWKHlocBSbpoWnFzFy_aTE1vgl8j5wyyOQ39MqOpRqz2rErpEEGM3W85Ru0QgVz3zTsIO1vss33fjlqcutqoQ",
			now:     time.Unix(1515239022, 0),
			want:    "1234567890",
			wantErr: false,
		},
		{
			name:    "token_expired",
			tkn:     "eyJhbGciOiJSUzUxMiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE1MTYyNDYyMjIsImlhdCI6MTUxNjIzOTAyMiwiaXNzIjoiY29vbGNhci9hdXRoIiwic3ViIjoiMTIzNDU2Nzg5MCJ9.I1OUYsSEySSM4RKWdC7DHG506wDN22G7tc46HPpQKlZ1TooBF7AwcZNYcXCLUy6TmLJA1N2Xi6mXc8t-XZ8SxLug7MW0ozzNiMLiJ-ojOf4aKVawgxzTcpToAbpmCgZsQHwHYbryO0vNA8-uP832HCpoy0WXJqZTneFuW_EMuv8pXT7ga7gG6PIvaSY7Cz_fH3ZtUWV7W8MwyGFsdi_cYRI7GwJuhJjJDWgCDD8UpPYfvwUEqNokt3Axiq7R8UKcnwWKHlocBSbpoWnFzFy_aTE1vgl8j5wyyOQ39MqOpRqz2rErpEEGM3W85Ru0QgVz3zTsIO1vss33fjlqcutqoQ",
			now:     time.Unix(1517239022, 0),
			wantErr: true,
		},
		{
			name:    "bad_token",
			tkn:     "bad_token",
			now:     time.Unix(1517239022, 0),
			wantErr: true,
		},
		{
			name:    "wrong_signature",
			tkn:     "KBFOBs5n7eKrMKprLXFyhIve1GMtFN19WAR5u8ubX8vmYR8e5aiQXcaua0NVMcbaNBNUyFLkfwWQesLIUfHi5UzLWBCwZryk85bMh7y1UXwLuNKg4o-Ds4HUpwD3JOGWKP5QNB-jxLDjGRK0un81SZ1RTemxiU_UlK17Zo7zmiQCpq3AQWBMRdivslEAGYTmVD_3e8_3GzCA35kYajTTt34rb3VQbxmlyFsm3yUJ2jHZLovr94zHy_5lwAktmqto2cwBqVY2okD5QKAtBSJToEpuENf9h39pcQ4EX_ujWwpPD-28brBcuA2iXND-gWfBWu4VpRmF7PbEPUpSRtsACw",
			now:     time.Unix(1515239022, 0),
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			accountID, err := v.Verify(c.tkn, jwt.WithTimeFunc(func() time.Time {
				return c.now
			}))
			if !c.wantErr && err != nil {
				t.Errorf("verification failed: %v", err)
			}
			if !c.wantErr && err != nil {
				t.Errorf("verification failed: %v", err)
			}
			if c.wantErr && err == nil {
				t.Errorf("want err; got no err")
			}
			if accountID != c.want {
				t.Errorf("wrong account id. want: %q, got: %q", c.want, accountID)
			}
		})
	}
}
