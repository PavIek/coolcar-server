package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const privateKey = `-----BEGIN RSA PRIVATE KEY-----
MIIEogIBAAKCAQBudrUNwDLgvL26lC+1MMzcrWcelJA3Iru+0IJjYoV5B4jrAfei
aj33+QeLKEp5cgl/DgQFqeB5nxSUGDtIEpwsi9og1BHWXbQ5yK2AB7ACpIJ6uZ/P
uo5EmTHXWPUACSAR2FttWmfGEfKuzcbEt5T1SfKEqmvMQwjl1d4N1yVoAwjgNbxZ
4k1kDSMI7rrzpAIceRXZgsDte4em0fFmAfepZ7BWlWkymuNF8HjtzmXvgQGcKe5B
Xn5HaSz8+OvxkdUvTIpZrq0kbIJbvrkLbw9SoGQMMNdKt7tSsH2CnkUq1GkHEopY
xxK+J7YZsVaw4sq1DxghU24hDzH9d0HHGhDvAgMBAAECggEAKWvsAocCzREZWCB/
L0NoXovLckUlOveUTT4k1p24DSVNK0qmkEmkiRrhwEXQf2/KrdEUowcLfK+xaMMZ
X7JSy8V5evvq4GZs0Yo1vR+k2ajUoK6AhcWf2YtUjDr4TBYf53Eo/316EmTiirfx
BA0PF1euUB8Toxmz+XNT+/6kMTcLNPYLENjORmV+b/qMckfpRqEdxF00VArwnvEQ
uduJVSvoOuE3mg+hKMwKF8ADv8yoIt4Q9plJ/c2h6IcgaLxvSoOm94fgBJerjDDz
Vj8JUiJ5wnbq/hFlfUVK0Nn6ihAvwIrBMt5NjJZetjHwWrxrjlJTntPXIkq5ZMrY
GXVRSQKBgQC754oaRwffyEy63CWcPUqtOG4m8D5KY1y0bElAFY6XKSrIjPWo0V41
+8Kt9xDPLkzXPM4T4BR4ehROfe5czVeNXrO2mGi5StaYzIJIPmNhK/d87GFRBOU4
ZNihbi+P1PlSaoWAYtHKsbNjWyDTYj4Az81J37Xn8w63pwUD9hPEiwKBgQCWfsGy
O1CGg3jFNH6SIqwsRNg6qMaItvvpGGksifCb9vgrVZAEQ95ruFu+ZyvOkkftaqjD
ofIF+mus1hi0ylHCp1iMeArxxaaJW+/pQxvqJClraVkmfNy24fBRb/A1pGn4l6D4
MXHlkQ3ri/uVn7ORRVserLVpMq48/G4Auj+drQKBgC77K1p6nAtlx1mJJZY09PDu
hQwTUV/EDC/IS2BMg4Rj9KCELf/xqT6SHhDlDzzd9LR0LYpmonek/mLJtclaRiPA
o+ppnPWHMrStnX12q95l4dFIQOTC9pTtEgT6ycWKmHP00kBRdObbG2EiLcjsbVhC
nK910cOWz/03M1fUNQkVAoGACsBfgiYuqI138U7AxBvqBPeeIwKvvFCmSo7N5Lqu
D9ZjAGWKdmOK3lM7aqzgOk/FB7cY+3D0Y2zyiFR7S18w3CEseEyTK5adQS7qQtXi
hqWyt9O85L0C36Xgj1DZ7lsinvnmLBUMOARW5D8J6DSSlYxI6DYad7uBKyY1jaPA
q7kCgYEAhRfFU3IkvE+GgfsCknFD3FMEMWBzrqMfgdf2ObOt1wHoRI6FHnyUeyKt
3TEQM1E9rOBCCpLRkqNjj443ahfklFno2uVpzRv+URWSlERMiBu+4t82zrRKMf5k
TDeA168wp86RahSTWaTRZzioZTlSZaZzIkV/ylvx7ZLER1Xfko4=
-----END RSA PRIVATE KEY-----`

func TestGenerateToken(t *testing.T) {
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(privateKey))
	if err != nil {
		t.Fatalf("cannot parse private key: %v", err)
	}
	g := NewJWTTokenGen("coolcar/auth", key)
	g.nowFunc = func() time.Time {
		return time.Unix(1516239022, 0)
	}
	tkn, err := g.GenerateToken("1234567890", 2*time.Hour)
	if err != nil {
		t.Errorf("cannot generate token: %v", err)
	}
	want := "eyJhbGciOiJSUzUxMiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE1MTYyNDYyMjIsImlhdCI6MTUxNjIzOTAyMiwiaXNzIjoiY29vbGNhci9hdXRoIiwic3ViIjoiMTIzNDU2Nzg5MCJ9.I1OUYsSEySSM4RKWdC7DHG506wDN22G7tc46HPpQKlZ1TooBF7AwcZNYcXCLUy6TmLJA1N2Xi6mXc8t-XZ8SxLug7MW0ozzNiMLiJ-ojOf4aKVawgxzTcpToAbpmCgZsQHwHYbryO0vNA8-uP832HCpoy0WXJqZTneFuW_EMuv8pXT7ga7gG6PIvaSY7Cz_fH3ZtUWV7W8MwyGFsdi_cYRI7GwJuhJjJDWgCDD8UpPYfvwUEqNokt3Axiq7R8UKcnwWKHlocBSbpoWnFzFy_aTE1vgl8j5wyyOQ39MqOpRqz2rErpEEGM3W85Ru0QgVz3zTsIO1vss33fjlqcutqoQ"
	if tkn != want {
		t.Errorf("wrong token generated. want: %q; got: %q", want, tkn)
	}
}
