package efris

import (
	"crypto/rsa"
	"sync"
	"testing"
)

var (
	testKeyOnce sync.Once
	testKey     *rsa.PrivateKey
)

func testPrivateKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	testKeyOnce.Do(func() {
		key, err := ParsePrivateKey([]byte(testPrivateKeyPEM))
		if err != nil {
			panic(err)
		}
		testKey = key
	})
	return testKey
}

// Throwaway 2048-bit key generated for unit tests. It is not a taxpayer key.
const testPrivateKeyPEM = `-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC6XziwqNt0fTGt
xcuokLQSK7r/ZduS7PIdy0UrIqTTIGktASEyRZQBXrdy40UsUb5xlWlFl3mPNjLB
/7raCVpGfA30XryTmL3j8/T/ZCatV28aqYfUWIWBobGV3x7Vuip6wJ3nokLjYewO
O/zjkCcvXAtJmB6V57BFnORjn5EFqUFIDsxcDvPOvCKB72uIHaTzFRiUbfD0CuMz
Fp29DPPzEIE/qLBc4oy3tPwKOZorUjG/mKaAn3WaTHZ4CFa2V04D+o9jBN+J6WL3
whEbttWTv7SHk1N0JqEcDp6Lyem70gaUf8jFdsvrZ5aFNsA82aCRGSNhF6MCmdvh
Wba0lrP5AgMBAAECggEABsw2qWfHSrTrZgJ5SVhLmDiE42WLh1P+XWyc/b6dy98l
Cnw9yQGR5iVWbtRh2gTPtLngVtExS3lwNfR32zIpWytYoPQ4wZqIOh3+/NNFuFFn
l9vdPJqzEpO+8/NMtHP2slp/pGAP5iubyLeSo5mOCMcgvES5o/ozyx42sFw0wG5v
inKXuzx+sv6ZT4BXojma297K8REzE/rcZPAP0x7Oz9WuhE/9df+V5LDFp3RLaW9s
ie/B+J2H9c0D79u21UzXuwthALnw4HZ43SoKkK7cxX9BjoDcb4jHb1ryH2fsL/WL
0ROmTFb5BgyYqbfh2j4VupXv20VQSVbDMROBQ2iwhwKBgQDf7MNH50Pzka4p8oho
yhRS1VjxCWMJDx9F65dpwO8qPP4cSMjJ3za2+gZKKid7DtTtkjIE61RSIIAdgMmF
W3BA3ZX6W/2izOg48Rr/gcozDGRDsUg7Ia1z6mtCdX2koMIdo1/9BRxkKt1+DW1K
QwTrzk947cte3KahtMAfshoa2wKBgQDVEWiXr7BrG+yXA+BPy9seLvSGU2c6/jgk
Q9kzXs79oBmgmW7Zfe8aPyAXBs2f3PUlC5qzjx+VkYExzNrlHl5n8wdi14gOY10o
8kXg979wgaFtivpw1Hnq57yzux57iOlFvq+RNPsd5T4VJmO2Zfr0RKQlnJ/gvcVJ
Ml+73BwiuwKBgQCSbdklY+3jkRg7BgZ9v+eaYzlOJb1FZ0YkCvNwjGHZVRk2lcH3
gKfe75C9XuOCbSiAUmGzJdB2BBrDMDyXoDu/rycsGIu7shMJaWEmRFFdIHVQbtW1
FUi/zENnqj0HMri9eOCELJtsRTuh+lXFgh3ttXPyuE2NMu0kQXaBQ44ekQKBgBxr
1A3Xy6qd8PM7+yHpyXK/RLLeUTjXTFnaCxEFJotCXejETrsIR2qy3O71Y1xdtv2Y
DKzC/K2Q2TDxaImDgYhQLL4MjgONUZHyr0uRAKJbSFM6ZKnETfb9rngzD5/e5W7+
PqEZ9h1IxP1BP6/G7rDCrzqtJ85swfI/m/GNLNudAoGAcNO2gOhk3Lru7GDrraP2
hbHMnZmDXI4+d72z63xAfvwtkbWmxzPoyvNsROZ9UYVzBgqYjbmhtzwIzKJMP0KF
KzSQxzyoSKO19bVFpO0drrdXok8LXd3n5h6aL6XeipYuxgYg225Jeauaoe1gxgS4
fvpEr6xqy/lMG556u6Tzyrc=
-----END PRIVATE KEY-----
`
