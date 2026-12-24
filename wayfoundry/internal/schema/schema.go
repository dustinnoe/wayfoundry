// Package schema generates self-contained JSON Schema draft 2020-12 documents
// from Go contract structs (using go/types, zero execution) and validates
// runtime JSON payloads against those schemas per WF-CONTRACT-001..006 and WF-FILE-006..010.
package schema

import (
	"fmt"
	"go/constant"
	"go/types"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
)

const (
	DefaultMaxStringLen     = 4096
	DefaultMaxCollectionLen = 256
	MaxStringCeiling        = 65536
	MaxCollectionCeiling    = 10000
)

var (
	jsonFieldNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	resourceNameRe  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,126}(?:/[A-Za-z0-9][A-Za-z0-9._-]{0,126})?$`)
	rfc3339UTCRe    = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](?:\.[0-9]{0,8}[1-9])?Z$`)
	durationRe      = regexp.MustCompile(`^[1-9][0-9]*(ms|s|m|h)$`)
	uuidRe          = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	decimalRe       = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?$`)
)

// GeneratedContract holds a self-contained JSON Schema 2020-12 document and its canonical digest.
type GeneratedContract struct {
	Schema     map[string]any
	SchemaJSON []byte
	Digest     string
	Fields     map[string]FieldInfo
}

// FieldInfo captures flattened top-level field metadata (used for WF-AUTHOR-059 auto-init proof and prompt variable checking).
type FieldInfo struct {
	JSONName   string
	Required   bool
	Schema     map[string]any
	SchemaHash string
	GoType     types.Type
	EnumValues []string
}

// GenerateFromType builds a self-contained JSON Schema draft 2020-12 from a go/types.Type
// (must be an exported named struct or struct type).
func GenerateFromType(t types.Type, schemaID, title string, enumLookup func(*types.Named) []string) (*GeneratedContract, error) {
	ctx := &genContext{
		visiting:   make(map[types.Type]bool),
		enumLookup: enumLookup,
	}
	rootObj, fields, err := ctx.buildStructSchema(t, true)
	if err != nil {
		return nil, err
	}
	rootObj["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	if schemaID != "" {
		rootObj["$id"] = schemaID
	}
	if title != "" {
		rootObj["title"] = title
	}
	digest, canonBytes, err := canon.DigestJSON(rootObj)
	if err != nil {
		return nil, err
	}
	return &GeneratedContract{
		Schema:     rootObj,
		SchemaJSON: canonBytes,
		Digest:     digest,
		Fields:     fields,
	}, nil
}

type genContext struct {
	visiting   map[types.Type]bool
	enumLookup func(*types.Named) []string
}

func (c *genContext) buildStructSchema(t types.Type, isRoot bool) (map[string]any, map[string]FieldInfo, error) {
	if isForbiddenRuntimeType(t) {
		return nil, nil, fmt.Errorf("WF-AUTHOR-047: forbidden runtime type %s in contract", t.String())
	}
	if c.visiting[t] {
		return nil, nil, fmt.Errorf("WF-CONTRACT-002: cyclic contract type %s is forbidden", t.String())
	}
	c.visiting[t] = true
	defer delete(c.visiting, t)

	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return nil, nil, fmt.Errorf("WF-CONTRACT-001: contract root must be a struct, got %s", t.String())
	}

	props := make(map[string]any)
	fields := make(map[string]FieldInfo)
	var required []string

	if err := c.collectStructFields(st, props, fields, &required, isRoot); err != nil {
		return nil, nil, err
	}

	sort.Strings(required)
	doc := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties":           props,
	}
	if len(required) > 0 {
		doc["required"] = required
	}
	return doc, fields, nil
}

func (c *genContext) collectStructFields(st *types.Struct, props map[string]any, fields map[string]FieldInfo, required *[]string, allowEmbedInput bool) error {
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if !f.Exported() {
			return fmt.Errorf("WF-CONTRACT-001: unexported field %q is forbidden in contract struct", f.Name())
		}
		if f.Embedded() {
			// Per WF-FILE-007: State may embed Input directly; other anonymous embeddings are forbidden.
			named, isNamed := f.Type().(*types.Named)
			if !allowEmbedInput || !isNamed || named.Obj().Name() != "Input" {
				return fmt.Errorf("WF-FILE-007: anonymous embedding of %s is forbidden (only State embedding Input is allowed)", f.Type().String())
			}
			embeddedSt, ok := named.Underlying().(*types.Struct)
			if !ok {
				return fmt.Errorf("WF-FILE-007: embedded Input must be a struct")
			}
			if err := c.collectStructFields(embeddedSt, props, fields, required, false); err != nil {
				return err
			}
			continue
		}

		tag := reflect.StructTag(st.Tag(i))
		jsonTag := tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			return fmt.Errorf("WF-FILE-007: field %q must declare an explicit lower_snake json tag", f.Name())
		}
		jParts := strings.Split(jsonTag, ",")
		jsonName := jParts[0]
		if !jsonFieldNameRe.MatchString(jsonName) {
			return fmt.Errorf("WF-FILE-007: json field name %q on %q must be lower_snake_case", jsonName, f.Name())
		}
		if _, dup := props[jsonName]; dup {
			return fmt.Errorf("WF-FILE-007: colliding json field name %q", jsonName)
		}
		jsonOmitEmpty := false
		for _, opt := range jParts[1:] {
			if opt == "omitempty" {
				jsonOmitEmpty = true
			} else if opt != "" {
				return fmt.Errorf("WF-FILE-007: unsupported json tag option %q on field %q", opt, f.Name())
			}
		}

		valTag := tag.Get("validate")
		vOpts, err := parseValidateTag(valTag)
		if err != nil {
			return fmt.Errorf("WF-FILE-010: field %q: %w", f.Name(), err)
		}

		ft := f.Type()
		isPtr := false
		isOption := false
		if ptr, ok := ft.(*types.Pointer); ok {
			isPtr = true
			ft = ptr.Elem()
		} else if optElem, ok := unwrapWayfoundryOption(ft); ok {
			isOption = true
			ft = optElem
		}

		isOptional := isPtr || isOption
		if isOptional {
			if !jsonOmitEmpty {
				return fmt.Errorf("WF-CONTRACT-005: optional field %q must include json omitempty", f.Name())
			}
		} else {
			if jsonOmitEmpty || vOpts.omitempty {
				return fmt.Errorf("WF-CONTRACT-005: value field %q cannot use omitempty (use pointer or wayfoundry.Option[T])", f.Name())
			}
		}

		fieldSchema, enumVals, err := c.buildFieldSchema(ft, vOpts)
		if err != nil {
			return fmt.Errorf("field %q: %w", f.Name(), err)
		}

		props[jsonName] = fieldSchema
		if !isOptional {
			*required = append(*required, jsonName)
		}
		sh, _, _ := canon.DigestJSON(fieldSchema)
		fields[jsonName] = FieldInfo{
			JSONName:   jsonName,
			Required:   !isOptional,
			Schema:     fieldSchema,
			SchemaHash: sh,
			GoType:     f.Type(),
			EnumValues: enumVals,
		}
	}
	return nil
}

type validateOpts struct {
	omitempty    bool
	required     bool
	hasMin       bool
	min          int64
	hasMax       bool
	max          int64
	hasGte       bool
	gte          float64
	hasLte       bool
	lte          float64
	resourceName bool
}

func parseValidateTag(tag string) (validateOpts, error) {
	var out validateOpts
	if strings.TrimSpace(tag) == "" {
		return out, nil
	}
	seen := make(map[string]bool)
	for _, part := range strings.Split(tag, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return out, fmt.Errorf("empty validate directive")
		}
		key, val, hasEq := strings.Cut(part, "=")
		if seen[key] {
			return out, fmt.Errorf("repeated validate directive %q", key)
		}
		seen[key] = true
		switch key {
		case "omitempty":
			if hasEq {
				return out, fmt.Errorf("omitempty takes no value")
			}
			out.omitempty = true
		case "required":
			if hasEq {
				return out, fmt.Errorf("required takes no value")
			}
			out.required = true
		case "resource_name":
			if hasEq {
				return out, fmt.Errorf("resource_name takes no value")
			}
			out.resourceName = true
		case "min":
			n, err := strconv.ParseInt(val, 10, 64)
			if !hasEq || err != nil || n < 0 {
				return out, fmt.Errorf("invalid min=%q", val)
			}
			out.hasMin = true
			out.min = n
		case "max":
			n, err := strconv.ParseInt(val, 10, 64)
			if !hasEq || err != nil || n < 0 {
				return out, fmt.Errorf("invalid max=%q", val)
			}
			out.hasMax = true
			out.max = n
		case "gte":
			f, err := strconv.ParseFloat(val, 64)
			if !hasEq || err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
				return out, fmt.Errorf("invalid gte=%q", val)
			}
			out.hasGte = true
			out.gte = f
		case "lte":
			f, err := strconv.ParseFloat(val, 64)
			if !hasEq || err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
				return out, fmt.Errorf("invalid lte=%q", val)
			}
			out.hasLte = true
			out.lte = f
		default:
			return out, fmt.Errorf("unknown validate directive %q", key)
		}
	}
	if out.hasMin && out.hasMax && out.min > out.max {
		return out, fmt.Errorf("contradictory bounds: min=%d > max=%d", out.min, out.max)
	}
	if out.hasGte && out.hasLte && out.gte > out.lte {
		return out, fmt.Errorf("contradictory bounds: gte=%v > lte=%v", out.gte, out.lte)
	}
	return out, nil
}

func (c *genContext) buildFieldSchema(t types.Type, v validateOpts) (map[string]any, []string, error) {
	if isForbiddenRuntimeType(t) {
		return nil, nil, fmt.Errorf("WF-AUTHOR-047: forbidden runtime type %s in contract", t.String())
	}

	// Check well-known named types first
	if named, ok := t.(*types.Named); ok {
		pkgPath := ""
		if named.Obj().Pkg() != nil {
			pkgPath = named.Obj().Pkg().Path()
		}
		name := named.Obj().Name()

		if pkgPath == "time" && name == "Time" {
			return map[string]any{
				"type":    "string",
				"format":  "date-time",
				"pattern": rfc3339UTCRe.String(),
			}, nil, nil
		}
		if pkgPath == "time" && name == "Duration" {
			return map[string]any{
				"type":      "string",
				"pattern":   durationRe.String(),
				"maxLength": 16,
			}, nil, nil
		}
		if strings.HasSuffix(pkgPath, "/artifact") && name == "Ref" {
			return artifactRefSchema(), nil, nil
		}
		if strings.HasSuffix(pkgPath, "wayfoundry") {
			switch name {
			case "URI":
				return map[string]any{"type": "string", "format": "uri", "minLength": 1, "maxLength": 2048}, nil, nil
			case "UUID":
				return map[string]any{"type": "string", "pattern": uuidRe.String()}, nil, nil
			case "Decimal":
				return map[string]any{"type": "string", "pattern": decimalRe.String(), "maxLength": 64}, nil, nil
			}
		}

		// Named string enum (WF-FILE-010)
		if basic, ok := named.Underlying().(*types.Basic); ok && basic.Kind() == types.String {
			var vals []string
			if c.enumLookup != nil {
				vals = c.enumLookup(named)
			}
			if len(vals) > 0 {
				sort.Strings(vals)
				return map[string]any{
					"type": "string",
					"enum": vals,
				}, vals, nil
			}
		}
	}

	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch u.Kind() {
		case types.String:
			if v.hasGte || v.hasLte {
				return nil, nil, fmt.Errorf("WF-FILE-010: gte/lte not valid on string")
			}
			s := map[string]any{"type": "string"}
			maxLen := int64(DefaultMaxStringLen)
			if v.resourceName {
				s["pattern"] = resourceNameRe.String()
				maxLen = 255
			}
			if v.hasMax {
				if v.max > MaxStringCeiling {
					return nil, nil, fmt.Errorf("WF-FILE-010: string max=%d exceeds ceiling %d", v.max, MaxStringCeiling)
				}
				maxLen = v.max
			}
			s["maxLength"] = maxLen
			minLen := int64(0)
			if v.required {
				minLen = 1
			}
			if v.hasMin && v.min > minLen {
				minLen = v.min
			}
			if minLen > 0 {
				s["minLength"] = minLen
			}
			return s, nil, nil

		case types.Bool:
			if v.required || v.hasMin || v.hasMax || v.hasGte || v.hasLte || v.resourceName {
				return nil, nil, fmt.Errorf("WF-FILE-010: validate bounds not valid on bool")
			}
			return map[string]any{"type": "boolean"}, nil, nil

		case types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
			types.Uint, types.Uint8, types.Uint16, types.Uint32:
			if v.required || v.hasMin || v.hasMax || v.resourceName {
				return nil, nil, fmt.Errorf("WF-FILE-010: string/collection directives not valid on integer")
			}
			minVal, maxVal := intRangeForKind(u.Kind())
			if v.hasGte {
				if int64(v.gte) > minVal {
					minVal = int64(v.gte)
				}
			}
			if v.hasLte {
				if int64(v.lte) < maxVal {
					maxVal = int64(v.lte)
				}
			}
			return map[string]any{
				"type":    "integer",
				"minimum": minVal,
				"maximum": maxVal,
			}, nil, nil

		case types.Float64:
			if v.required || v.hasMin || v.hasMax || v.resourceName {
				return nil, nil, fmt.Errorf("WF-FILE-010: string/collection directives not valid on float64")
			}
			s := map[string]any{"type": "number"}
			if v.hasGte {
				s["minimum"] = v.gte
			}
			if v.hasLte {
				s["maximum"] = v.lte
			}
			return s, nil, nil

		default:
			return nil, nil, fmt.Errorf("WF-FILE-008: unsupported scalar type %s", t.String())
		}

	case *types.Slice:
		// Reject []byte (WF-FILE-008)
		if elemBasic, ok := u.Elem().Underlying().(*types.Basic); ok && (elemBasic.Kind() == types.Byte || elemBasic.Kind() == types.Uint8) {
			return nil, nil, fmt.Errorf("WF-FILE-008: byte slices are forbidden in contracts (use artifact.Ref)")
		}
		if v.hasGte || v.hasLte || v.resourceName {
			return nil, nil, fmt.Errorf("WF-FILE-010: numeric/resource_name directives not valid on slice")
		}
		itemSchema, _, err := c.buildFieldSchema(u.Elem(), validateOpts{})
		if err != nil {
			return nil, nil, err
		}
		maxItems := int64(DefaultMaxCollectionLen)
		if v.hasMax {
			if v.max > MaxCollectionCeiling {
				return nil, nil, fmt.Errorf("WF-FILE-010: slice max=%d exceeds ceiling %d", v.max, MaxCollectionCeiling)
			}
			maxItems = v.max
		}
		s := map[string]any{
			"type":     "array",
			"items":    itemSchema,
			"maxItems": maxItems,
		}
		minItems := int64(0)
		if v.required {
			minItems = 1
		}
		if v.hasMin && v.min > minItems {
			minItems = v.min
		}
		if minItems > 0 {
			s["minItems"] = minItems
		}
		return s, nil, nil

	case *types.Map:
		keyBasic, ok := u.Key().Underlying().(*types.Basic)
		if !ok || keyBasic.Kind() != types.String {
			return nil, nil, fmt.Errorf("WF-CONTRACT-004: map keys must be string, got %s", u.Key().String())
		}
		if v.hasGte || v.hasLte || v.resourceName {
			return nil, nil, fmt.Errorf("WF-FILE-010: numeric/resource_name directives not valid on map")
		}
		valSchema, _, err := c.buildFieldSchema(u.Elem(), validateOpts{})
		if err != nil {
			return nil, nil, err
		}
		maxProps := int64(DefaultMaxCollectionLen)
		if v.hasMax {
			if v.max > MaxCollectionCeiling {
				return nil, nil, fmt.Errorf("WF-FILE-010: map max=%d exceeds ceiling %d", v.max, MaxCollectionCeiling)
			}
			maxProps = v.max
		}
		s := map[string]any{
			"type":                 "object",
			"additionalProperties": valSchema,
			"maxProperties":        maxProps,
		}
		minProps := int64(0)
		if v.required {
			minProps = 1
		}
		if v.hasMin && v.min > minProps {
			minProps = v.min
		}
		if minProps > 0 {
			s["minProperties"] = minProps
		}
		return s, nil, nil

	case *types.Struct:
		sub, _, err := c.buildStructSchema(t, false)
		return sub, nil, err

	default:
		return nil, nil, fmt.Errorf("WF-CONTRACT-004: unsupported contract type %s", t.String())
	}
}

func intRangeForKind(k types.BasicKind) (int64, int64) {
	switch k {
	case types.Int8:
		return math.MinInt8, math.MaxInt8
	case types.Int16:
		return math.MinInt16, math.MaxInt16
	case types.Int32:
		return math.MinInt32, math.MaxInt32
	case types.Uint8:
		return 0, math.MaxUint8
	case types.Uint16:
		return 0, math.MaxUint16
	case types.Uint32:
		return 0, math.MaxUint32
	case types.Uint:
		return 0, wayfoundry.MaxIJSONInt
	default:
		return wayfoundry.MinIJSONInt, wayfoundry.MaxIJSONInt
	}
}

func unwrapWayfoundryOption(t types.Type) (types.Type, bool) {
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Name() != "Option" {
		return nil, false
	}
	if named.Obj().Pkg() == nil || !strings.HasSuffix(named.Obj().Pkg().Path(), "wayfoundry") {
		return nil, false
	}
	targs := named.TypeArgs()
	if targs == nil || targs.Len() != 1 {
		return nil, false
	}
	return targs.At(0), true
}

func isForbiddenRuntimeType(t types.Type) bool {
	s := t.String()
	forbidden := []string{
		"flow.NodeContext",
		"flow.ItemContext",
		"flow.Definition",
		"flow.GraphRef",
		"tool.Context",
		"tool.PreviewContext",
		"tool.Outcome",
		"tool.Definition",
		"tool.Ref",
		"generated.Registry",
		"model.Provider",
	}
	for _, f := range forbidden {
		if strings.Contains(s, f) {
			return true
		}
	}
	return false
}

// CollectPackageStringEnums scans a go/types.Package for declared string enum constants (WF-FILE-010).
func CollectPackageStringEnums(pkg *types.Package) map[*types.Named][]string {
	res := make(map[*types.Named][]string)
	if pkg == nil {
		return res
	}
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		c, ok := obj.(*types.Const)
		if !ok {
			continue
		}
		named, ok := c.Type().(*types.Named)
		if !ok {
			continue
		}
		if basic, ok := named.Underlying().(*types.Basic); !ok || basic.Kind() != types.String {
			continue
		}
		if c.Val().Kind() == constant.String {
			sv := constant.StringVal(c.Val())
			if sv != "" {
				res[named] = append(res[named], sv)
			}
		}
	}
	for k, vals := range res {
		sort.Strings(vals)
		res[k] = uniqueStrings(vals)
	}
	return res
}

func uniqueStrings(in []string) []string {
	if len(in) == 0 {
		return in
	}
	out := []string{in[0]}
	for _, s := range in[1:] {
		if s != out[len(out)-1] {
			out = append(out, s)
		}
	}
	return out
}

func artifactRefSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required": []string{
			"schema_version", "artifact_id", "version", "media_type",
			"size_bytes", "digest", "logical_role", "sensitivity_classification",
			"created_at", "created_by", "access_scope", "provenance",
		},
		"properties": map[string]any{
			"schema_version":             map[string]any{"const": wayfoundry.SpecVersion},
			"artifact_id":                map[string]any{"type": "string", "pattern": `^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`},
			"version":                    map[string]any{"type": "integer", "minimum": int64(1), "maximum": wayfoundry.MaxIJSONInt},
			"media_type":                 map[string]any{"type": "string", "pattern": `^[A-Za-z0-9!#$&^_.+-]+/[A-Za-z0-9!#$&^_.+-]+$`},
			"size_bytes":                 map[string]any{"type": "integer", "minimum": int64(0), "maximum": wayfoundry.MaxIJSONInt},
			"digest":                     map[string]any{"type": "string", "pattern": `^sha256:[0-9a-f]{64}$`},
			"logical_role":               map[string]any{"type": "string", "pattern": `^[a-z][a-z0-9_]{0,63}$`},
			"sensitivity_classification": map[string]any{"type": "string", "enum": []string{"public", "internal", "confidential", "restricted"}},
			"created_at":                 map[string]any{"type": "string", "pattern": rfc3339UTCRe.String()},
			"created_by": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []string{"run_id", "graph_id", "node_id"},
				"properties": map[string]any{
					"run_id":   map[string]any{"type": "string"},
					"graph_id": map[string]any{"type": "string"},
					"node_id":  map[string]any{"type": "string"},
				},
			},
			"access_scope": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"provenance": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []string{"operation_ids", "input_artifact_ids"},
				"properties": map[string]any{
					"operation_ids":      map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"input_artifact_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
			},
			"metadata": map[string]any{"type": "object"},
		},
	}
}

// ValidateJSON validates raw JSON bytes strictly against a generated JSON Schema 2020-12 map (WF-CONTRACT-003, WF-CONTRACT-006).
func ValidateJSON(schemaDoc map[string]any, raw []byte) error {
	val, err := canon.DecodeStrict(raw)
	if err != nil {
		return err
	}
	return validateValue(schemaDoc, val, "$")
}

// ValidateZeroValue checks whether the canonical Go zero value for a required contract field
// (where nil slices/maps are canonically encoded as [] / {}) satisfies its JSON Schema (WF-AUTHOR-059).
func ValidateZeroValue(sch map[string]any, path string) error {
	zv := zeroValueForSchema(sch)
	return validateValue(sch, zv, path)
}

func zeroValueForSchema(sch map[string]any) any {
	typ, _ := sch["type"].(string)
	switch typ {
	case "string":
		return ""
	case "integer", "number":
		return int64(0)
	case "boolean":
		return false
	case "array":
		return []any{}
	case "object":
		obj := make(map[string]any)
		props, _ := sch["properties"].(map[string]any)
		if reqRaw, ok := sch["required"]; ok {
			for _, reqName := range toStringSlice(reqRaw) {
				if sub, ok := props[reqName].(map[string]any); ok {
					obj[reqName] = zeroValueForSchema(sub)
				}
			}
		}
		return obj
	default:
		return nil
	}
}

func validateValue(sch map[string]any, val any, path string) error {
	if cVal, hasConst := sch["const"]; hasConst {
		if fmt.Sprint(val) != fmt.Sprint(cVal) {
			return fmt.Errorf("%s: expected const %v, got %v", path, cVal, val)
		}
		return nil
	}
	typ, _ := sch["type"].(string)
	switch typ {
	case "object":
		obj, ok := val.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: expected object", path)
		}
		if reqRaw, ok := sch["required"]; ok {
			for _, r := range toStringSlice(reqRaw) {
				if _, exists := obj[r]; !exists {
					return fmt.Errorf("%s: missing required field %q", path, r)
				}
			}
		}
		if minP, ok := toInt64(sch["minProperties"]); ok && int64(len(obj)) < minP {
			return fmt.Errorf("%s: object has %d properties, minimum is %d", path, len(obj), minP)
		}
		if maxP, ok := toInt64(sch["maxProperties"]); ok && int64(len(obj)) > maxP {
			return fmt.Errorf("%s: object has %d properties, maximum is %d", path, len(obj), maxP)
		}
		props, _ := sch["properties"].(map[string]any)
		addProps := sch["additionalProperties"]
		for k, v := range obj {
			if props != nil {
				if ps, known := props[k].(map[string]any); known {
					if err := validateValue(ps, v, path+"."+k); err != nil {
						return err
					}
					continue
				}
			}
			if apBool, ok := addProps.(bool); ok && !apBool {
				return fmt.Errorf("%s: unknown property %q", path, k)
			}
			if apMap, ok := addProps.(map[string]any); ok {
				if err := validateValue(apMap, v, path+"."+k); err != nil {
					return err
				}
			}
		}
	case "array":
		arr, ok := val.([]any)
		if !ok {
			return fmt.Errorf("%s: expected array", path)
		}
		if minI, ok := toInt64(sch["minItems"]); ok && int64(len(arr)) < minI {
			return fmt.Errorf("%s: array has %d items, minimum is %d", path, len(arr), minI)
		}
		if maxI, ok := toInt64(sch["maxItems"]); ok && int64(len(arr)) > maxI {
			return fmt.Errorf("%s: array has %d items, maximum is %d", path, len(arr), maxI)
		}
		if itemSch, ok := sch["items"].(map[string]any); ok {
			for i, item := range arr {
				if err := validateValue(itemSch, item, fmt.Sprintf("%s[%d]", path, i)); err != nil {
					return err
				}
			}
		}
	case "string":
		s, ok := val.(string)
		if !ok {
			return fmt.Errorf("%s: expected string", path)
		}
		rc := int64(utf8.RuneCountInString(s))
		if minL, ok := toInt64(sch["minLength"]); ok && rc < minL {
			return fmt.Errorf("%s: string length %d < minLength %d", path, rc, minL)
		}
		if maxL, ok := toInt64(sch["maxLength"]); ok && rc > maxL {
			return fmt.Errorf("%s: string length %d > maxLength %d", path, rc, maxL)
		}
		if pat, ok := sch["pattern"].(string); ok && pat != "" {
			re, err := regexp.Compile(pat)
			if err == nil {
				checkStr := s
				if pat == resourceNameRe.String() {
					checkStr = norm.NFC.String(s)
				}
				if !re.MatchString(checkStr) {
					return fmt.Errorf("%s: string %q does not match pattern", path, s)
				}
			}
		}
		if enumRaw, ok := sch["enum"]; ok {
			allowed := toStringSlice(enumRaw)
			found := false
			for _, a := range allowed {
				if a == s {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("%s: string %q not in enum %v", path, s, allowed)
			}
		}
	case "integer":
		iv, ok := toExactInt64(val)
		if !ok {
			return fmt.Errorf("%s: expected integer", path)
		}
		if minV, ok := toFloat64(sch["minimum"]); ok && float64(iv) < minV {
			return fmt.Errorf("%s: integer %d < minimum %v", path, iv, minV)
		}
		if maxV, ok := toFloat64(sch["maximum"]); ok && float64(iv) > maxV {
			return fmt.Errorf("%s: integer %d > maximum %v", path, iv, maxV)
		}
	case "number":
		fv, ok := toFloat64(val)
		if !ok {
			return fmt.Errorf("%s: expected number", path)
		}
		if minV, ok := toFloat64(sch["minimum"]); ok && fv < minV {
			return fmt.Errorf("%s: number %v < minimum %v", path, fv, minV)
		}
		if maxV, ok := toFloat64(sch["maximum"]); ok && fv > maxV {
			return fmt.Errorf("%s: number %v > maximum %v", path, fv, maxV)
		}
	case "boolean":
		if _, ok := val.(bool); !ok {
			return fmt.Errorf("%s: expected boolean", path)
		}
	}
	return nil
}

func toStringSlice(v any) []string {
	switch tv := v.(type) {
	case []string:
		return tv
	case []any:
		out := make([]string, 0, len(tv))
		for _, it := range tv {
			if s, ok := it.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func toInt64(v any) (int64, bool) {
	switch tv := v.(type) {
	case int64:
		return tv, true
	case int:
		return int64(tv), true
	case float64:
		if math.Trunc(tv) == tv {
			return int64(tv), true
		}
		return 0, false
	default:
		return 0, false
	}
}

func toExactInt64(v any) (int64, bool) {
	switch tv := v.(type) {
	case int64:
		return tv, true
	case int:
		return int64(tv), true
	case float64:
		if !math.IsNaN(tv) && !math.IsInf(tv, 0) && math.Trunc(tv) == tv {
			return int64(tv), true
		}
		return 0, false
	default:
		return 0, false
	}
}

func toFloat64(v any) (float64, bool) {
	switch tv := v.(type) {
	case float64:
		if math.IsNaN(tv) || math.IsInf(tv, 0) {
			return 0, false
		}
		return tv, true
	case int64:
		return float64(tv), true
	case int:
		return float64(tv), true
	default:
		return 0, false
	}
}
