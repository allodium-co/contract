package tokenclaims

const (
	ClaimIssuer            = "iss"
	ClaimSubject           = "sub"
	ClaimAudience          = "aud"
	ClaimExpiry            = "exp"
	ClaimNotBefore         = "nbf"
	ClaimIssuedAt          = "iat"
	ClaimJWTID             = "jti"
	ClaimType              = "typ"
	ClaimAuthorizedParty   = "azp"
	ClaimConfirmation      = "cnf"
	ClaimConfirmationJKT   = "jkt"
	ClaimPreferredUsername = "preferred_username"
	ClaimGroups            = "groups"
	ClaimRoles             = "allodium_roles"
	ClaimMachine           = "allodium_machine"
)

const (
	TokenTypeDPoP   = "DPoP"
	TokenTypeBearer = "Bearer"
)

type Confirmation struct {
	JKT string `json:"jkt,omitempty"`
}

type Payload struct {
	Issuer            string        `json:"iss"`
	Subject           string        `json:"sub"`
	Audience          string        `json:"aud"`
	Expiry            int64         `json:"exp"`
	NotBefore         int64         `json:"nbf,omitempty"`
	IssuedAt          int64         `json:"iat,omitempty"`
	JWTID             string        `json:"jti,omitempty"`
	Type              string        `json:"typ"`
	AuthorizedParty   string        `json:"azp,omitempty"`
	Confirmation      *Confirmation `json:"cnf,omitempty"`
	PreferredUsername string        `json:"preferred_username"`
	Groups            []string      `json:"groups,omitempty"`
	Roles             []Role        `json:"allodium_roles,omitempty"`
	Machine           bool          `json:"allodium_machine,omitempty"`
}
