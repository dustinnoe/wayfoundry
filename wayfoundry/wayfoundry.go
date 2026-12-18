// Package wayfoundry defines profile constants and semantic contract wrapper types
// for the WAYFOUNDRY-RUNTIME 0.1.0-alpha specification.
package wayfoundry

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	// ProfileIdentity is the exact normative profile identifier (WF-SPEC-006).
	ProfileIdentity = "WAYFOUNDRY-RUNTIME 0.1.0-alpha"
	// SpecVersion is the runtime specification and generated schema version (WF-SPEC-003).
	SpecVersion = "0.1.0-alpha"
	// CoreSpecVersion is the pinned AI-HARNESS-ARCH version (WF-CORE-001).
	CoreSpecVersion = "1.0.0"
	// CoreSourceCommit is the pinned AI-HARNESS-ARCH commit (WF-CORE-001).
	CoreSourceCommit = "66aeb8342ca2aa459479de80969793dfd946c2e0"

	// MaxIJSONInt is the inclusive upper bound for RFC 8785 / I-JSON integers (2^53 - 1).
	MaxIJSONInt int64 = 9007199254740991
	// MinIJSONInt is the inclusive lower bound for RFC 8785 / I-JSON integers -(2^53 - 1).
	MinIJSONInt int64 = -9007199254740991
)

// Option represents an explicitly optional contract value (WF-CONTRACT-005).
// Absence is allowed when tagged with omitempty; explicit JSON null is rejected.
type Option[T any] struct {
	set   bool
	value T
}

// Some constructs a populated Option.
func Some[T any](v T) Option[T] {
	return Option[T]{set: true, value: v}
}

// None constructs an absent Option.
func None[T any]() Option[T] {
	return Option[T]{}
}

// IsSet reports whether the Option carries a value.
func (o Option[T]) IsSet() bool {
	return o.set
}

// IsZero reports whether the Option is absent (enables Go 1.24+ omitzero/omitempty checks).
func (o Option[T]) IsZero() bool {
	return !o.set
}

// Value returns the contained value and whether it is present.
func (o Option[T]) Value() (T, bool) {
	return o.value, o.set
}

// MarshalJSON marshals the contained value when present.
func (o Option[T]) MarshalJSON() ([]byte, error) {
	if !o.set {
		return []byte("null"), nil
	}
	return json.Marshal(o.value)
}

// UnmarshalJSON decodes a non-null JSON value into the Option.
// Per WF-FILE-010, explicit JSON null is rejected for optional contract fields.
func (o *Option[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return fmt.Errorf("wayfoundry.Option: explicit JSON null is forbidden")
	}
	var v T
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	o.value = v
	o.set = true
	return nil
}

// URI is a canonical RFC 3986 URI contract wrapper (WF-FILE-009).
type URI string

// Validate checks that u is a valid absolute URI.
func (u URI) Validate() error {
	s := string(u)
	if s == "" || len(s) > 2048 {
		return fmt.Errorf("wayfoundry.URI: invalid length")
	}
	parsed, err := url.Parse(s)
	if err != nil || parsed.Scheme == "" {
		return fmt.Errorf("wayfoundry.URI: must be a valid URI with scheme")
	}
	return nil
}

// UUID is a canonical lowercase UUID contract wrapper (WF-FILE-009).
type UUID string

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Validate checks that u is a canonical lowercase hyphenated UUID.
func (u UUID) Validate() error {
	if !uuidRe.MatchString(string(u)) {
		return fmt.Errorf("wayfoundry.UUID: invalid canonical UUID %q", string(u))
	}
	return nil
}

// Decimal is a canonical base-10 decimal string contract wrapper (WF-FILE-009).
type Decimal string

var decimalRe = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?$`)

// Validate checks that d is a canonical base-10 decimal string without leading zeroes or exponents.
func (d Decimal) Validate() error {
	s := string(d)
	if !decimalRe.MatchString(s) || s == "-0" {
		return fmt.Errorf("wayfoundry.Decimal: invalid canonical decimal %q", s)
	}
	if strings.Contains(s, ".") && strings.HasSuffix(s, "0") {
		// Allow trailing fractional zeros only if not malformed; check parseable.
		if _, err := strconv.ParseFloat(s, 64); err != nil {
			return fmt.Errorf("wayfoundry.Decimal: unparseable decimal %q", s)
		}
	}
	return nil
}
