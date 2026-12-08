package clusterspec

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash/crc32"
	"math/big"
	"regexp"
	"time"
	"unicode"
	"unicode/utf8"
)

// ServiceAccountClientIDPrefix starts every service account's client ID, which
// is also its Keycloak client ID and the user-id of its Basic credentials.
const ServiceAccountClientIDPrefix = "svc-"

// MaxServiceAccountClientIDLen keeps a client ID within one DNS label.
const MaxServiceAccountClientIDLen = 63

// MaxServiceAccountDisplayNameLen is the longest display name, in characters.
const MaxServiceAccountDisplayNameLen = 128

// MaxServiceAccountSecrets is the number of secret slots per service account:
// the current secret and the one it is being rotated to, so a rotation has a
// grace period without downtime.
const MaxServiceAccountSecrets = 2

// A service account secret is
//
//	"alm_svc_" + 43 base62 characters + a 6-character base62 checksum
//
// The 43 random characters carry 256 bits of entropy. The checksum is the
// CRC-32 (IEEE) of everything before it, written as a big-endian base62
// number padded with '0' to 6 characters. It lets a secret scanner recognise
// a real secret and lets the gateway refuse a mistyped one before hashing; it
// is not a security property. Base62 digits are 0-9, then A-Z, then a-z.
const (
	ServiceAccountSecretPrefix = "alm_svc_"
	serviceAccountSecretBody   = 43
	serviceAccountSecretCRC    = 6
	// ServiceAccountSecretLen is the length of every well-formed secret.
	ServiceAccountSecretLen = len(ServiceAccountSecretPrefix) + serviceAccountSecretBody + serviceAccountSecretCRC
	base62Digits            = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

// SecretHashHMACSHA256 is the hash of a ServiceAccountSecret: HMAC-SHA256
// keyed with the slot's 16-byte random Salt, over the whole secret string,
// prefix and checksum included. The secret has 256 bits of entropy, so a fast
// hash is enough: there is nothing to brute-force, and a slow password hash
// would only add CPU to every request the gateway checks.
const SecretHashHMACSHA256 = "hmac-sha256"

const (
	secretSaltLen = 16
	secretHashLen = sha256.Size
)

var serviceAccountClientID = regexp.MustCompile(`^svc-[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// ServiceAccountSpec is the desired state of one service account: a machine
// identity that authenticates at the data plane's gateway with
// "Authorization: Basic <ClientID>:<secret>". It carries no secret, only the
// hashes the gateway checks a secret against, and no network restriction.
//
// Removing an account from desired state revokes it. An account that fails
// Validate is treated as absent, so it is revoked too.
type ServiceAccountSpec struct {
	// ClientID is "svc-" followed by a lowercase RFC 1123 label, 63
	// characters at most in all.
	ClientID string `json:"clientId"`
	// DisplayName is the name people gave the account, for logs and audit.
	DisplayName string `json:"displayName"`
	// Enabled must be true for the gateway to accept the account's secrets.
	// A missing field means disabled.
	Enabled bool `json:"enabled,omitempty"`
	// Secrets holds up to MaxServiceAccountSecrets slots. The gateway
	// accepts a secret that matches any slot that has not expired.
	Secrets []ServiceAccountSecret `json:"secrets,omitempty"`
}

// ServiceAccountSecret is one secret slot: how to check a secret, never the
// secret. Exactly one of ExpiresAt and NeverExpires is set, so a missing
// expiry is malformed rather than "never".
type ServiceAccountSecret struct {
	// Alg names the hash. SecretHashHMACSHA256 is the only one so far. A
	// slot with an Alg the gateway does not know never matches.
	Alg string `json:"alg"`
	// Salt is the HMAC key, 16 random bytes per slot.
	Salt []byte `json:"salt"`
	// Hash is the HMAC-SHA256 of the secret, 32 bytes.
	Hash []byte `json:"hash"`
	// ExpiresAt is when the slot stops matching.
	ExpiresAt time.Time `json:"expiresAt,omitzero"`
	// NeverExpires says the slot has no expiry.
	NeverExpires bool `json:"neverExpires,omitempty"`
}

// ServiceAccountStatus is what the gateway observed about one service
// account. The control plane keeps the latest LastUsedAt it has seen: an
// agent that restarts may report an older value, or none.
type ServiceAccountStatus struct {
	ClientID string `json:"clientId"`
	// LastUsedAt is when the gateway last accepted the account's secret.
	LastUsedAt time.Time `json:"lastUsedAt,omitzero"`
	// LastUsedIP is the client IP of that request, as the gateway's trusted
	// proxy reported it: an IPv4 or IPv6 address, with no port.
	LastUsedIP string `json:"lastUsedIp,omitempty"`
}

// Validate rejects an account the gateway must not serve. A slot whose Alg it
// does not know passes, so a newer control plane can add a hash while an
// older agent keeps serving the account's other slot.
func (a ServiceAccountSpec) Validate() error {
	if !ValidServiceAccountClientID(a.ClientID) {
		return fmt.Errorf("clientId %q is not %s followed by a lowercase DNS label", a.ClientID, ServiceAccountClientIDPrefix)
	}
	if err := validateDisplayName(a.DisplayName); err != nil {
		return err
	}
	if len(a.Secrets) > MaxServiceAccountSecrets {
		return fmt.Errorf("%d secrets, at most %d allowed", len(a.Secrets), MaxServiceAccountSecrets)
	}
	for i, s := range a.Secrets {
		if err := s.validate(); err != nil {
			return fmt.Errorf("secrets[%d]: %w", i, err)
		}
	}
	return nil
}

func (s ServiceAccountSecret) validate() error {
	if s.Alg == "" {
		return errors.New("alg is required")
	}
	if s.Alg == SecretHashHMACSHA256 {
		if len(s.Salt) != secretSaltLen {
			return fmt.Errorf("salt is %d bytes, want %d", len(s.Salt), secretSaltLen)
		}
		if len(s.Hash) != secretHashLen {
			return fmt.Errorf("hash is %d bytes, want %d", len(s.Hash), secretHashLen)
		}
	}
	if s.NeverExpires == !s.ExpiresAt.IsZero() {
		return errors.New("exactly one of expiresAt and neverExpires must be set")
	}
	return nil
}

// Accepts reports whether the gateway may accept secret for this account at
// now: the account is enabled, secret is well-formed, and it matches a slot
// that has not expired.
func (a ServiceAccountSpec) Accepts(secret string, now time.Time) bool {
	if !a.Enabled || !ValidServiceAccountSecret(secret) {
		return false
	}
	for _, s := range a.Secrets {
		if !s.Expired(now) && s.Matches(secret) {
			return true
		}
	}
	return false
}

// Expired reports whether the slot has stopped matching at now.
func (s ServiceAccountSecret) Expired(now time.Time) bool {
	return !s.NeverExpires && !now.Before(s.ExpiresAt)
}

// Matches reports whether secret hashes to the slot's Hash. It ignores
// expiry; Accepts checks both.
func (s ServiceAccountSecret) Matches(secret string) bool {
	if s.Alg != SecretHashHMACSHA256 || len(s.Salt) != secretSaltLen || len(s.Hash) != secretHashLen {
		return false
	}
	return hmac.Equal(hmacSHA256(s.Salt, secret), s.Hash)
}

// HashServiceAccountSecret returns a slot for secret with a fresh salt. The
// caller sets ExpiresAt or NeverExpires.
func HashServiceAccountSecret(secret string) (ServiceAccountSecret, error) {
	if !ValidServiceAccountSecret(secret) {
		return ServiceAccountSecret{}, errors.New("not a well-formed service account secret")
	}
	salt := make([]byte, secretSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return ServiceAccountSecret{}, fmt.Errorf("read random bytes: %w", err)
	}
	return ServiceAccountSecret{Alg: SecretHashHMACSHA256, Salt: salt, Hash: hmacSHA256(salt, secret)}, nil
}

func hmacSHA256(key []byte, secret string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(secret))
	return m.Sum(nil)
}

// NewServiceAccountSecret returns a fresh secret that ValidServiceAccountSecret
// accepts.
func NewServiceAccountSecret() (string, error) {
	body := make([]byte, serviceAccountSecretBody)
	limit := big.NewInt(int64(len(base62Digits)))
	for i := range body {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", fmt.Errorf("read random bytes: %w", err)
		}
		body[i] = base62Digits[n.Int64()]
	}
	unchecked := ServiceAccountSecretPrefix + string(body)
	return unchecked + secretChecksum(unchecked), nil
}

// ValidServiceAccountSecret reports whether secret has the service account
// secret format and a correct checksum. It says nothing about whether any
// account accepts it.
func ValidServiceAccountSecret(secret string) bool {
	if len(secret) != ServiceAccountSecretLen || secret[:len(ServiceAccountSecretPrefix)] != ServiceAccountSecretPrefix {
		return false
	}
	for i := len(ServiceAccountSecretPrefix); i < len(secret); i++ {
		if !isBase62(secret[i]) {
			return false
		}
	}
	split := len(secret) - serviceAccountSecretCRC
	return secretChecksum(secret[:split]) == secret[split:]
}

func secretChecksum(unchecked string) string {
	sum := crc32.ChecksumIEEE([]byte(unchecked))
	out := make([]byte, serviceAccountSecretCRC)
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = base62Digits[sum%62]
		sum /= 62
	}
	return string(out)
}

func isBase62(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

// ValidServiceAccountClientID reports whether id can name a service account.
func ValidServiceAccountClientID(id string) bool {
	return len(id) <= MaxServiceAccountClientIDLen && serviceAccountClientID.MatchString(id)
}

func validateDisplayName(name string) error {
	if name == "" {
		return errors.New("displayName is required")
	}
	if !utf8.ValidString(name) {
		return errors.New("displayName is not valid UTF-8")
	}
	if n := utf8.RuneCountInString(name); n > MaxServiceAccountDisplayNameLen {
		return fmt.Errorf("displayName is %d characters, at most %d allowed", n, MaxServiceAccountDisplayNameLen)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return errors.New("displayName contains a control character")
		}
	}
	return nil
}
