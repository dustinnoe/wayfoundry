// Package artifact defines run-owned artifact references and commit/read APIs
// per WF-ARTIFACT-001..006 and WF-AUTHOR-062..068.
package artifact

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/cap"
)

// Sensitivity classifies artifact access and redaction policy.
type Sensitivity string

const (
	Public       Sensitivity = "public"
	Internal     Sensitivity = "internal"
	Confidential Sensitivity = "confidential"
	Restricted   Sensitivity = "restricted"
)

// Valid reports whether s is a valid closed Sensitivity value.
func (s Sensitivity) Valid() bool {
	switch s {
	case Public, Internal, Confidential, Restricted:
		return true
	default:
		return false
	}
}

// CreatedBy identifies the run, graph, and node that committed an artifact.
type CreatedBy struct {
	RunID   string `json:"run_id"`
	GraphID string `json:"graph_id"`
	NodeID  string `json:"node_id"`
}

// Provenance tracks operation and input artifact lineage.
type Provenance struct {
	OperationIDs     []string `json:"operation_ids"`
	InputArtifactIDs []string `json:"input_artifact_ids"`
}

// Ref is an immutable, locator-free, credential-free artifact reference DTO (WF-ARTIFACT-002).
type Ref struct {
	data cap.ArtifactRefData
}

// FromData wraps internal wire data into an immutable Ref.
func FromData(d cap.ArtifactRefData) Ref {
	return Ref{data: d}
}

// Data returns a copy of the underlying wire data.
func (r Ref) Data() cap.ArtifactRefData {
	return r.data
}

// ArtifactID returns the UUIDv7 artifact identifier.
func (r Ref) ArtifactID() string { return r.data.ArtifactID }

// Version returns the positive immutable artifact version.
func (r Ref) Version() int64 { return r.data.Version }

// MediaType returns the MIME media type.
func (r Ref) MediaType() string { return r.data.MediaType }

// SizeBytes returns the verified byte length.
func (r Ref) SizeBytes() int64 { return r.data.SizeBytes }

// Digest returns the SHA-256 content digest ("sha256:...").
func (r Ref) Digest() string { return r.data.Digest }

// LogicalRole returns the application logical role.
func (r Ref) LogicalRole() string { return r.data.LogicalRole }

// Sensitivity returns the sensitivity classification.
func (r Ref) Sensitivity() Sensitivity { return Sensitivity(r.data.SensitivityClassification) }

// CreatedAt returns the UTC RFC 3339 creation timestamp.
func (r Ref) CreatedAt() string { return r.data.CreatedAt }

// CreatedBy returns creation ownership metadata.
func (r Ref) CreatedBy() CreatedBy {
	return CreatedBy{
		RunID:   r.data.CreatedBy.RunID,
		GraphID: r.data.CreatedBy.GraphID,
		NodeID:  r.data.CreatedBy.NodeID,
	}
}

// AccessScope returns a copy of the access scope list.
func (r Ref) AccessScope() []string {
	out := make([]string, len(r.data.AccessScope))
	copy(out, r.data.AccessScope)
	return out
}

// Provenance returns artifact lineage.
func (r Ref) Provenance() Provenance {
	ops := make([]string, len(r.data.Provenance.OperationIDs))
	copy(ops, r.data.Provenance.OperationIDs)
	ins := make([]string, len(r.data.Provenance.InputArtifactIDs))
	copy(ins, r.data.Provenance.InputArtifactIDs)
	return Provenance{OperationIDs: ops, InputArtifactIDs: ins}
}

// Metadata returns a shallow copy of optional scalar metadata.
func (r Ref) Metadata() map[string]any {
	if r.data.Metadata == nil {
		return nil
	}
	out := make(map[string]any, len(r.data.Metadata))
	for k, v := range r.data.Metadata {
		out[k] = v
	}
	return out
}

// MarshalJSON encodes Ref according to artifact-reference.schema.json.
func (r Ref) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.data)
}

// UnmarshalJSON decodes Ref according to artifact-reference.schema.json.
func (r *Ref) UnmarshalJSON(b []byte) error {
	var d cap.ArtifactRefData
	if err := json.Unmarshal(b, &d); err != nil {
		return err
	}
	r.data = d
	return nil
}

// Invoker is a closed runtime capability interface implemented by flow.NodeContext.
type Invoker interface {
	ArtifactRuntime(cap.Seal) cap.ArtifactRuntime
}

var (
	logicalRoleRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	mediaTypeRe   = regexp.MustCompile(`^[A-Za-z0-9!#$&^_.+-]+/[A-Za-z0-9!#$&^_.+-]+$`)
)

// CommitJSON canonicalizes, hashes, and durably commits a typed JSON artifact (WF-AUTHOR-062..063).
func CommitJSON[V any](ctx Invoker, logicalRole string, sensitivity Sensitivity, value V) (Ref, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return Ref{}, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "validation",
			Code:      "ARTIFACT_ENCODE_FAILED",
			Message:   "failed to encode JSON artifact payload",
			Retryable: false,
		}}
	}
	return CommitBytes(ctx, logicalRole, "application/json", sensitivity, raw)
}

// CommitBytes hashes and durably commits raw bytes as an immutable artifact (WF-AUTHOR-062..063).
func CommitBytes(ctx Invoker, logicalRole, mediaType string, sensitivity Sensitivity, value []byte) (Ref, error) {
	if ctx == nil {
		return Ref{}, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "bug",
			Code:      "ARTIFACT_CONTEXT_NIL",
			Message:   "artifact invoker context is nil",
			Retryable: false,
		}}
	}
	if !logicalRoleRe.MatchString(logicalRole) {
		return Ref{}, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "validation",
			Code:      "ARTIFACT_INVALID_ROLE",
			Message:   fmt.Sprintf("invalid logical role %q (must match ^[a-z][a-z0-9_]{0,63}$)", logicalRole),
			Retryable: false,
		}}
	}
	if !mediaTypeRe.MatchString(mediaType) {
		return Ref{}, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "validation",
			Code:      "ARTIFACT_INVALID_MEDIA_TYPE",
			Message:   fmt.Sprintf("invalid media type %q", mediaType),
			Retryable: false,
		}}
	}
	if !sensitivity.Valid() {
		return Ref{}, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "validation",
			Code:      "ARTIFACT_INVALID_SENSITIVITY",
			Message:   fmt.Sprintf("invalid sensitivity %q", sensitivity),
			Retryable: false,
		}}
	}
	rt := ctx.ArtifactRuntime(cap.Seal{})
	if rt == nil {
		return Ref{}, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "authorization",
			Code:      "ARTIFACT_CAPABILITY_UNAVAILABLE",
			Message:   "artifact commits are not permitted in this handler kind",
			Retryable: false,
		}}
	}
	refData, fail := rt.CommitArtifactBytes(logicalRole, mediaType, string(sensitivity), value)
	if fail != nil {
		return Ref{}, &cap.CapabilityErr{Fail: *fail}
	}
	return Ref{data: refData}, nil
}

// ReadJSON authorizes, verifies digest/size, and decodes a JSON artifact (WF-AUTHOR-065).
func ReadJSON[V any](ctx Invoker, ref Ref) (V, error) {
	var zero V
	const defaultMaxJSONBytes uint64 = 16 * 1024 * 1024
	raw, err := ReadBytes(ctx, ref, defaultMaxJSONBytes)
	if err != nil {
		return zero, err
	}
	var out V
	if err := json.Unmarshal(raw, &out); err != nil {
		return zero, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "validation",
			Code:      "ARTIFACT_DECODE_FAILED",
			Message:   "failed to decode JSON artifact payload",
			Retryable: false,
		}}
	}
	return out, nil
}

// ReadBytes authorizes, resolves private locator, verifies digest/size, and returns raw bytes (WF-AUTHOR-065).
func ReadBytes(ctx Invoker, ref Ref, maxBytes uint64) ([]byte, error) {
	if ctx == nil {
		return nil, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "bug",
			Code:      "ARTIFACT_CONTEXT_NIL",
			Message:   "artifact invoker context is nil",
			Retryable: false,
		}}
	}
	if maxBytes == 0 {
		return nil, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "validation",
			Code:      "ARTIFACT_INVALID_MAX_BYTES",
			Message:   "maxBytes must be positive",
			Retryable: false,
		}}
	}
	rt := ctx.ArtifactRuntime(cap.Seal{})
	if rt == nil {
		return nil, &cap.CapabilityErr{Fail: cap.FailureData{
			Kind:      "authorization",
			Code:      "ARTIFACT_CAPABILITY_UNAVAILABLE",
			Message:   "artifact reads are not permitted in this handler kind",
			Retryable: false,
		}}
	}
	raw, fail := rt.ReadArtifactBytes(ref.data, maxBytes)
	if fail != nil {
		return nil, &cap.CapabilityErr{Fail: *fail}
	}
	return raw, nil
}
