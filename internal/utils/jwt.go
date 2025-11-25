package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// -----------------------------------------------------------------------------
// WARNING: Do NOT hard-code your secret key in real applications.
// Move this to an environment variable, Kubernetes secret, or Vault.
// -----------------------------------------------------------------------------
const secretKey = "a-string-secret-at-least-256-bits-long"

// -----------------------------------------------------------------------------
// GenerateToken(coachId)
// Creates a signed JWT for a coach.
//
// Claims included:
//   - "coach_id" — the authenticated coach's ID
//   - "exp"      — expiration timestamp (24 hours)
//
// Steps:
//  1. Build jwt.MapClaims (payload)
//  2. Use HS256 signing method
//  3. Sign using secretKey
//
// -----------------------------------------------------------------------------
func GenerateToken(coachId int32) (string, error) {

	// Create token payload using a map (key/value claims)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"coach_id": coachId,                               // Store which coach is logged in
		"exp":      time.Now().Add(24 * time.Hour).Unix(), // Token expiration timestamp
	})

	// Sign the token with our secret key → returns a string like "eyJhbGciOi..."
	return token.SignedString([]byte(secretKey))
}

// -----------------------------------------------------------------------------
// ValidateToken(tokenString)
// Validates a JWT and extracts the coach ID.
//
// Steps:
//  1. Parse token and verify the signature
//  2. Ensure HS256 algorithm is used
//  3. Ensure token has not expired
//  4. Extract coach_id from claims
//
// Returns:
//   - coachId (int32)
//   - error if invalid or expired
//
// -----------------------------------------------------------------------------
func ValidateToken(tokenString string) (int32, error) {

	// Parse token and verify signature using our secretKey
	parsedToken, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {

		// Require HMAC/HS256 signing method (security hardening)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}

		// Provide secret key for signature verification
		return []byte(secretKey), nil
	})

	// Token is invalid (expired OR malformed OR wrong signature)
	if err != nil || !parsedToken.Valid {
		return 0, errors.New("invalid token")
	}

	// Extract claims
	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("could not parse claims")
	}

	// coach_id comes back as float64 from JSON → must convert
	coachId := int32(claims["coach_id"].(float64))

	return coachId, nil
}
