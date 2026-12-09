package clusterspec

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash/crc32"
	"net/netip"
	"regexp"
	"time"
	"unicode"
	"unicode/utf8"
)

const ServiceAccountClientIDPrefix = "svc-"

const MaxServiceAccountClientIDLen = 63

const MaxServiceAccountDisplayNameLen = 128

const MaxServiceAccountSecrets = 2

const (
	ServiceAccountSecretPrefix = "alm_svc_"
	serviceAccountSecretBody   = 43
	serviceAccountSecretCRC    = 6
	ServiceAccountSecretLen    = len(ServiceAccountSecretPrefix) + serviceAccountSecretBody + serviceAccountSecretCRC
	base62Digits               = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

const SecretHashHMACSHA256 = "hmac-sha256"

const (
	secretSaltLen = 16
	secretHashLen = sha256.Size
)

var serviceAccountClientID = regexp.MustCompile(`^svc-[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

type ServiceAccountSpec struct {
	ClientID    string                 `json:"clientId"`
	DisplayName string                 `json:"displayName"`
	Enabled     bool                   `json:"enabled,omitempty"`
	Secrets     []ServiceAccountSecret `json:"secrets,omitempty"`
}

type ServiceAccountSecret struct {
	Alg          string    `json:"alg"`
	Salt         []byte    `json:"salt"`
	Hash         []byte    `json:"hash"`
	ExpiresAt    time.Time `json:"expiresAt,omitzero"`
	NeverExpires bool      `json:"neverExpires,omitempty"`
}

type ServiceAccountStatus struct {
	ClientID   string    `json:"clientId"`
	LastUsedAt time.Time `json:"lastUsedAt,omitzero"`
	LastUsedIP string    `json:"lastUsedIp,omitempty"`
}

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
		if err := s.hmacShape(); err != nil {
			return err
		}
	}
	if s.NeverExpires == !s.ExpiresAt.IsZero() {
		return errors.New("exactly one of expiresAt and neverExpires must be set")
	}
	return nil
}

func (s ServiceAccountSecret) hmacShape() error {
	if len(s.Salt) != secretSaltLen {
		return fmt.Errorf("salt is %d bytes, want %d", len(s.Salt), secretSaltLen)
	}
	if len(s.Hash) != secretHashLen {
		return fmt.Errorf("hash is %d bytes, want %d", len(s.Hash), secretHashLen)
	}
	return nil
}

func IndexServiceAccounts(accounts []ServiceAccountSpec) (map[string]ServiceAccountSpec, error) {
	count := map[string]int{}
	for _, a := range accounts {
		count[a.ClientID]++
	}
	index := map[string]ServiceAccountSpec{}
	var errs []error
	for i, a := range accounts {
		switch err := a.Validate(); {
		case err != nil:
			errs = append(errs, fmt.Errorf("serviceAccounts[%d]: %w", i, err))
		case count[a.ClientID] > 1:
			errs = append(errs, fmt.Errorf("serviceAccounts[%d]: clientId %q appears %d times", i, a.ClientID, count[a.ClientID]))
		default:
			index[a.ClientID] = a
		}
	}
	return index, errors.Join(errs...)
}

func (a ServiceAccountSpec) Accepts(secret string, now time.Time) bool {
	if !a.Enabled || !ValidServiceAccountSecret(secret) || a.Validate() != nil {
		return false
	}
	for _, s := range a.Secrets {
		if !s.Expired(now) && s.Matches(secret) {
			return true
		}
	}
	return false
}

func (s ServiceAccountSecret) Expired(now time.Time) bool {
	return !s.NeverExpires && !now.Before(s.ExpiresAt)
}

func (s ServiceAccountSecret) Matches(secret string) bool {
	if s.Alg != SecretHashHMACSHA256 || s.hmacShape() != nil {
		return false
	}
	return hmac.Equal(hmacSHA256(s.Salt, secret), s.Hash)
}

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

func NewServiceAccountSecret() (string, error) {
	body := make([]byte, 0, serviceAccountSecretBody)
	buf := make([]byte, 64)
	for len(body) < serviceAccountSecretBody {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("read random bytes: %w", err)
		}
		for _, b := range buf {
			if b < 248 && len(body) < serviceAccountSecretBody {
				body = append(body, base62Digits[b%62])
			}
		}
	}
	unchecked := ServiceAccountSecretPrefix + string(body)
	return unchecked + secretChecksum(unchecked), nil
}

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
		if unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) {
			return fmt.Errorf("displayName contains the control or format character %U", r)
		}
	}
	return nil
}

func (s ServiceAccountStatus) Validate() error {
	if !ValidServiceAccountClientID(s.ClientID) {
		return fmt.Errorf("clientId %q is not %s followed by a lowercase DNS label", s.ClientID, ServiceAccountClientIDPrefix)
	}
	if s.LastUsedIP == "" {
		return nil
	}
	ip, err := netip.ParseAddr(s.LastUsedIP)
	if err != nil || ip.Zone() != "" {
		return fmt.Errorf("lastUsedIp %q is not an IPv4 or IPv6 address", s.LastUsedIP)
	}
	return nil
}
