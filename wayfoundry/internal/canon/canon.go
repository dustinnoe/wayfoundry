// Package canon implements RFC 8785 JSON Canonicalization Scheme (JCS),
// SHA-256 digests, strict JSON decoding (duplicate keys, I-JSON bounds, UTF-8,
// finite numbers), UUIDv7 generation, UTC RFC 3339 timestamps, redaction,
// and resource scope expansion/normalization/disjointness proofs.
package canon

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
)

// DigestBytes returns lower-case "sha256:<64 hex chars>" (WF-MANIFEST-004).
func DigestBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// DigestJSON canonicalizes v per RFC 8785 and returns its SHA-256 digest and canonical bytes.
func DigestJSON(v any) (string, []byte, error) {
	c, err := Marshal(v)
	if err != nil {
		return "", nil, err
	}
	return DigestBytes(c), c, nil
}

// DigestRawJSON validates strict JSON bytes, canonicalizes per RFC 8785, and returns digest and canonical bytes.
func DigestRawJSON(raw []byte) (string, []byte, error) {
	val, err := DecodeStrict(raw)
	if err != nil {
		return "", nil, err
	}
	c, err := Marshal(val)
	if err != nil {
		return "", nil, err
	}
	return DigestBytes(c), c, nil
}

// Marshal serializes any Go value into RFC 8785 canonical JSON (WF-MANIFEST-004).
// It rejects non-finite floats, integers outside I-JSON range -(2^53-1)..(2^53-1), and invalid UTF-8.
func Marshal(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	parsed, err := DecodeStrict(raw)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := writeCanonical(&buf, parsed); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// MaxJSONDepth bounds nested JSON objects/arrays during strict decoding so
// pathological nesting fails fast at validation rather than mid-pipeline marshaling.
const MaxJSONDepth = 512

// DecodeStrict parses JSON bytes rejecting invalid UTF-8, duplicate object keys,
// non-finite numbers, integer overflow outside I-JSON bounds, excessive nesting depth,
// and trailing tokens (WF-CONTRACT-003, WF-MANIFEST-003).
func DecodeStrict(raw []byte) (any, error) {
	if !utf8.Valid(raw) {
		return nil, errors.New("invalid UTF-8 in JSON payload")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	val, err := decodeValue(dec, 0)
	if err != nil {
		return nil, err
	}
	// Ensure no trailing tokens.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, errors.New("trailing data after JSON value")
	}
	return val, nil
}

// DecodeStrictInto decodes strict JSON into dst, rejecting unknown fields, duplicate keys,
// invalid UTF-8, and out-of-range integers.
func DecodeStrictInto(raw []byte, dst any) error {
	if _, err := DecodeStrict(raw); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("trailing data after JSON value")
	}
	return nil
}

func decodeValue(dec *json.Decoder, depth int) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	return decodeFromToken(dec, tok, depth)
}

func decodeFromToken(dec *json.Decoder, tok json.Token, depth int) (any, error) {
	switch t := tok.(type) {
	case json.Delim:
		if depth+1 > MaxJSONDepth {
			return nil, fmt.Errorf("JSON nesting depth exceeds maximum %d", MaxJSONDepth)
		}
		switch t {
		case '{':
			obj := make(map[string]any)
			for dec.More() {
				kTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := kTok.(string)
				if !ok {
					return nil, errors.New("JSON object key must be string")
				}
				if _, dup := obj[key]; dup {
					return nil, fmt.Errorf("duplicate JSON object key %q", key)
				}
				val, err := decodeValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				obj[key] = val
			}
			// Consume closing '}'
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return obj, nil
		case '[':
			arr := make([]any, 0)
			for dec.More() {
				val, err := decodeValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				arr = append(arr, val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return arr, nil
		default:
			return nil, fmt.Errorf("unexpected delimiter %q", t)
		}
	case json.Number:
		s := string(t)
		if !strings.ContainsAny(s, ".eE") {
			i, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("integer overflow: %s", s)
			}
			if i < wayfoundry.MinIJSONInt || i > wayfoundry.MaxIJSONInt {
				return nil, fmt.Errorf("integer %d outside I-JSON safe range", i)
			}
			return i, nil
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, fmt.Errorf("non-finite or invalid number: %s", s)
		}
		return f, nil
	case string, bool, nil:
		return t, nil
	default:
		return nil, fmt.Errorf("unsupported JSON token %T", tok)
	}
}

func writeCanonical(buf *bytes.Buffer, v any) error {
	switch val := v.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if val {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case int64:
		if val < wayfoundry.MinIJSONInt || val > wayfoundry.MaxIJSONInt {
			return fmt.Errorf("integer %d outside I-JSON safe range", val)
		}
		buf.WriteString(strconv.FormatInt(val, 10))
	case float64:
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return errors.New("non-finite float in canonical JSON")
		}
		if val == 0 {
			buf.WriteByte('0')
		} else if math.Trunc(val) == val && val >= float64(wayfoundry.MinIJSONInt) && val <= float64(wayfoundry.MaxIJSONInt) {
			buf.WriteString(strconv.FormatInt(int64(val), 10))
		} else {
			buf.WriteString(strconv.FormatFloat(val, 'g', -1, 64))
		}
	case string:
		writeCanonicalString(buf, val)
	case []any:
		buf.WriteByte('[')
		for i, item := range val {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeCanonical(buf, item); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case map[string]any:
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		// RFC 8785 orders object property names by UTF-16 code units.
		sort.Slice(keys, func(i, j int) bool {
			return lessUTF16(keys[i], keys[j])
		})
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			writeCanonicalString(buf, k)
			buf.WriteByte(':')
			if err := writeCanonical(buf, val[k]); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	default:
		return fmt.Errorf("unexpected canonical JSON type %T", v)
	}
	return nil
}

func lessUTF16(a, b string) bool {
	if a == b {
		return false
	}
	ua := utf16.Encode([]rune(a))
	ub := utf16.Encode([]rune(b))
	n := len(ua)
	if len(ub) < n {
		n = len(ub)
	}
	for i := 0; i < n; i++ {
		if ua[i] != ub[i] {
			return ua[i] < ub[i]
		}
	}
	return len(ua) < len(ub)
}

func writeCanonicalString(buf *bytes.Buffer, s string) {
	buf.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\b':
			buf.WriteString(`\b`)
		case '\f':
			buf.WriteString(`\f`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(buf, `\u%04x`, r)
			} else {
				buf.WriteRune(r)
			}
		}
	}
	buf.WriteByte('"')
}

// FormatTimestamp formats t in UTC RFC 3339 with Z and no trailing fractional zeroes (WF-MANIFEST-006).
func FormatTimestamp(t time.Time) string {
	u := t.UTC()
	if u.Nanosecond() == 0 {
		return u.Format("2006-01-02T15:04:05Z")
	}
	s := u.Format("2006-01-02T15:04:05.999999999Z")
	return s
}

// UUIDSource generates UUIDv7 identifiers; injectable for deterministic L1 tests (WF-PERSIST-007).
type UUIDSource interface {
	NewUUIDv7() string
}

// RandomUUIDv7Source generates standard RFC 9562 UUIDv7 strings.
type RandomUUIDv7Source struct {
	mu      sync.Mutex
	lastMS  int64
	seq     uint16
	clockFn func() time.Time
}

// NewRandomUUIDv7Source creates a UUIDv7 generator using the provided clock (or time.Now).
func NewRandomUUIDv7Source(clockFn func() time.Time) *RandomUUIDv7Source {
	if clockFn == nil {
		clockFn = time.Now
	}
	return &RandomUUIDv7Source{clockFn: clockFn}
}

// NewUUIDv7 returns a monotonic RFC 9562 UUIDv7 string.
func (s *RandomUUIDv7Source) NewUUIDv7() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ms := s.clockFn().UTC().UnixMilli()
	if ms <= s.lastMS {
		ms = s.lastMS
		s.seq++
	} else {
		s.lastMS = ms
		s.seq = 0
	}
	var b [16]byte
	// 48-bit big-endian Unix timestamp in milliseconds
	b[0] = byte(ms >> 40)
	b[1] = byte(ms >> 32)
	b[2] = byte(ms >> 24)
	b[3] = byte(ms >> 16)
	b[4] = byte(ms >> 8)
	b[5] = byte(ms)

	var rnd [10]byte
	_, _ = rand.Read(rnd[:])
	// Version 7 in upper 4 bits of byte 6, plus monotonic sequence bits.
	b[6] = 0x70 | byte((s.seq>>8)&0x0f)
	b[7] = byte(s.seq & 0xff)
	// Variant 10xx in upper 2 bits of byte 8.
	b[8] = 0x80 | (rnd[0] & 0x3f)
	copy(b[9:], rnd[1:8])
	return formatUUID(b)
}

// DeterministicUUIDv7Source generates reproducible UUIDv7 values for L1 tests (WF-PERSIST-007).
type DeterministicUUIDv7Source struct {
	mu      sync.Mutex
	baseMS  int64
	counter uint64
}

// NewDeterministicUUIDv7Source creates a deterministic UUIDv7 source starting at baseTime.
func NewDeterministicUUIDv7Source(baseTime time.Time) *DeterministicUUIDv7Source {
	if baseTime.IsZero() {
		baseTime = time.Date(2026, 11, 21, 15, 0, 0, 0, time.UTC)
	}
	return &DeterministicUUIDv7Source{baseMS: baseTime.UTC().UnixMilli()}
}

// NewUUIDv7 returns the next deterministic valid UUIDv7.
func (s *DeterministicUUIDv7Source) NewUUIDv7() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter++
	c := s.counter
	ms := s.baseMS + int64(c)
	var b [16]byte
	b[0] = byte(ms >> 40)
	b[1] = byte(ms >> 32)
	b[2] = byte(ms >> 24)
	b[3] = byte(ms >> 16)
	b[4] = byte(ms >> 8)
	b[5] = byte(ms)
	b[6] = 0x70 | byte((c>>8)&0x0f)
	b[7] = byte(c & 0xff)
	b[8] = 0x80
	binary.BigEndian.PutUint64(b[8:16], (uint64(0x80)<<56)|c)
	return formatUUID(b)
}

func formatUUID(b [16]byte) string {
	var buf [36]byte
	hex.Encode(buf[0:8], b[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], b[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], b[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], b[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], b[10:16])
	return string(buf[:])
}

var uuidV7Re = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// IsValidUUIDv7 checks that s matches the RFC 9562 UUIDv7 pattern.
func IsValidUUIDv7(s string) bool {
	return uuidV7Re.MatchString(s)
}

// Scope normalization & disjointness proofs (WF-AUTHOR-035, WF-DSL-011, WF-SECURITY-001).

var (
	scopeNSRe          = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
	scopeLitSegRe      = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,63}$`)
	scopePlaceholderRe = regexp.MustCompile(`^\{([a-z][a-z0-9_]*)\}$`)
)

// ValidateScopeTemplate validates a static tool scope template and returns its placeholder field names.
func ValidateScopeTemplate(tmpl string) ([]string, error) {
	if len(tmpl) == 0 || len(tmpl) > 1024 {
		return nil, fmt.Errorf("invalid resource scope template %q", tmpl)
	}
	ns, path, ok := strings.Cut(tmpl, ":")
	if !ok || !scopeNSRe.MatchString(ns) || path == "" {
		return nil, fmt.Errorf("invalid resource scope template %q", tmpl)
	}
	segs := strings.Split(path, "/")
	if len(segs) > 32 {
		return nil, fmt.Errorf("scope template %q exceeds 32 path segments", tmpl)
	}
	var placeholders []string
	for _, seg := range segs {
		if m := scopePlaceholderRe.FindStringSubmatch(seg); m != nil {
			placeholders = append(placeholders, m[1])
		} else if seg == "." || seg == ".." {
			return nil, fmt.Errorf("scope template %q must not contain . or .. segments", tmpl)
		} else if !scopeLitSegRe.MatchString(seg) {
			return nil, fmt.Errorf("scope template %q has invalid segment %q", tmpl, seg)
		}
	}
	return placeholders, nil
}

// ExpandScopeTemplate expands placeholders from a decoded JSON input map, NFC-normalizes,
// rejects empty/./.. segments, and percent-encodes non-unreserved bytes with upper-case hex (WF-AUTHOR-035).
func ExpandScopeTemplate(tmpl string, inputObj map[string]any) (string, error) {
	parts := strings.SplitN(tmpl, ":", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("malformed scope template %q", tmpl)
	}
	ns := parts[0]
	rawSegs := strings.Split(parts[1], "/")
	var outSegs []string
	for _, seg := range rawSegs {
		if m := scopePlaceholderRe.FindStringSubmatch(seg); m != nil {
			field := m[1]
			val, ok := inputObj[field]
			if !ok || val == nil {
				return "", fmt.Errorf("missing scope placeholder field %q", field)
			}
			var strVal string
			switch tv := val.(type) {
			case string:
				strVal = tv
			case int64:
				strVal = strconv.FormatInt(tv, 10)
			case float64:
				if math.Trunc(tv) == tv {
					strVal = strconv.FormatInt(int64(tv), 10)
				} else {
					strVal = strconv.FormatFloat(tv, 'g', -1, 64)
				}
			case bool:
				strVal = strconv.FormatBool(tv)
			default:
				return "", fmt.Errorf("scope placeholder field %q must be scalar", field)
			}
			strVal = norm.NFC.String(strVal)
			if strVal == "" {
				return "", fmt.Errorf("scope placeholder %q expanded to empty value", field)
			}
			// A resource_name value like "acme/wayfoundry" contains a single slash separating owner/name.
			subSegs := strings.Split(strVal, "/")
			for _, sub := range subSegs {
				if sub == "" || sub == "." || sub == ".." {
					return "", fmt.Errorf("scope placeholder %q contains illegal segment %q", field, sub)
				}
				outSegs = append(outSegs, percentEncodeSegment(sub))
			}
		} else {
			if seg == "" || seg == "." || seg == ".." {
				return "", fmt.Errorf("illegal literal segment %q in scope", seg)
			}
			outSegs = append(outSegs, percentEncodeSegment(norm.NFC.String(seg)))
		}
	}
	expanded := ns + ":" + strings.Join(outSegs, "/")
	if len(expanded) > 1024 {
		return "", fmt.Errorf("expanded scope exceeds 1024 bytes")
	}
	return expanded, nil
}

func percentEncodeSegment(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isUnreserved(c) {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func isUnreserved(c byte) bool {
	return (c >= 'A' && c <= 'Z') ||
		(c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9') ||
		c == '-' || c == '.' || c == '_' || c == '~'
}

// ScopesOverlap reports whether two normalized scopes overlap (WF-AUTHOR-035):
// namespaces match AND either segment vector is a prefix of the other.
func ScopesOverlap(a, b string) bool {
	nsA, pathA, okA := strings.Cut(a, ":")
	nsB, pathB, okB := strings.Cut(b, ":")
	if !okA || !okB || nsA != nsB {
		return false
	}
	segsA := strings.Split(pathA, "/")
	segsB := strings.Split(pathB, "/")
	minLen := len(segsA)
	if len(segsB) < minLen {
		minLen = len(segsB)
	}
	for i := 0; i < minLen; i++ {
		if segsA[i] != segsB[i] {
			return false
		}
	}
	return true
}

// ScopeMatchesPattern checks whether a normalized concrete scope matches a policies.yaml scope rule
// supporting bounded single-segment wildcards "*" (WF-SECURITY-001).
func ScopeMatchesPattern(pattern, concrete string) bool {
	nsP, pathP, okP := strings.Cut(pattern, ":")
	nsC, pathC, okC := strings.Cut(concrete, ":")
	if !okP || !okC || nsP != nsC {
		return false
	}
	segsP := strings.Split(pathP, "/")
	segsC := strings.Split(pathC, "/")
	if len(segsP) != len(segsC) {
		return false
	}
	for i := range segsP {
		if segsP[i] == "*" {
			if segsC[i] == "" {
				return false
			}
			continue
		}
		if segsP[i] != segsC[i] {
			return false
		}
	}
	return true
}

// RedactSensitiveText strips common secret/token patterns before persistence or transport (WF-SECURITY-004..005).
var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/=-]{8,}`),
	regexp.MustCompile(`(?i)(api[_-]?key|token|secret|password|authorization)["']?\s*[:=]\s*["']?[A-Za-z0-9._~+/=-]{6,}`),
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{16,}`),
	regexp.MustCompile(`sk-[A-Za-z0-9]{16,}`),
}

// RedactString returns a redacted copy of s and whether any redaction occurred.
func RedactString(s string) (string, bool) {
	redacted := s
	changed := false
	for _, re := range secretPatterns {
		if re.MatchString(redacted) {
			redacted = re.ReplaceAllString(redacted, "[REDACTED]")
			changed = true
		}
	}
	return redacted, changed
}

// DeterministicRetryDelayMS computes the deterministic exponential backoff (250ms, 1s, 4s, cap 30s)
// with ±10% jitter derived from operationID and attempt number (WF-LIMIT-005).
func DeterministicRetryDelayMS(operationID string, retryAttempt uint32) int64 {
	var base int64
	switch retryAttempt {
	case 1:
		base = 250
	case 2:
		base = 1000
	case 3:
		base = 4000
	default:
		base = 4000
		for i := uint32(3); i < retryAttempt && base < 30000; i++ {
			base *= 4
			if base > 30000 {
				base = 30000
			}
		}
	}
	if base > 30000 {
		base = 30000
	}
	h := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", operationID, retryAttempt)))
	u := binary.BigEndian.Uint64(h[:8])
	// Map u into [-10%, +10%]
	jitterRange := base / 5 // 20% span (-10% to +10%)
	if jitterRange == 0 {
		return base
	}
	offset := int64(u%uint64(jitterRange+1)) - (base / 10)
	delay := base + offset
	if delay < 1 {
		delay = 1
	}
	return delay
}

// NormalizeLF normalizes CRLF and CR line endings to LF (WF-COMPILER-009).
func NormalizeLF(b []byte) []byte {
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	b = bytes.ReplaceAll(b, []byte("\r"), []byte("\n"))
	return b
}
