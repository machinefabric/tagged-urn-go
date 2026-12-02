package taggedurn

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func exact(value string) Constraint {
	return Exact(value)
}

// TEST0501: Tagged urn creation
func Test0501_TaggedUrnCreation(t *testing.T) {
	taggedUrn, err := NewTaggedUrnFromString("cap:transform;format=json;data-processing")

	assert.NoError(t, err)
	assert.NotNil(t, taggedUrn)
	assert.Equal(t, "cap", taggedUrn.GetPrefix())

	// data-processing is a valueless tag, stored as present (must-have-any)
	dataProcessing, exists := taggedUrn.GetTag("data-processing")
	assert.True(t, exists)
	assert.Equal(t, Present(), dataProcessing)

	assert.True(t, taggedUrn.HasMarkerTag("transform"))

	format, exists := taggedUrn.GetTag("format")
	assert.True(t, exists)
	assert.Equal(t, exact("json"), format)
}

// TEST0502: Custom prefix
func Test0502_CustomPrefix(t *testing.T) {
	urn, err := NewTaggedUrnFromString("myapp:generate;ext=pdf")
	require.NoError(t, err)

	assert.Equal(t, "myapp", urn.GetPrefix())
	assert.True(t, urn.HasMarkerTag("generate"))
	assert.Equal(t, "myapp:ext=pdf;generate", urn.ToString())
}

// TEST0503: Prefix case insensitive
func Test0503_PrefixCaseInsensitive(t *testing.T) {
	urn1, err := NewTaggedUrnFromString("CAP:test")
	require.NoError(t, err)
	urn2, err := NewTaggedUrnFromString("cap:test")
	require.NoError(t, err)
	urn3, err := NewTaggedUrnFromString("Cap:test")
	require.NoError(t, err)

	assert.Equal(t, "cap", urn1.GetPrefix())
	assert.Equal(t, "cap", urn2.GetPrefix())
	assert.Equal(t, "cap", urn3.GetPrefix())
	assert.True(t, urn1.Equals(urn2))
	assert.True(t, urn2.Equals(urn3))
}

// TEST0504: Prefix mismatch error
func Test0504_PrefixMismatchError(t *testing.T) {
	urn1, err := NewTaggedUrnFromString("cap:test")
	require.NoError(t, err)
	urn2, err := NewTaggedUrnFromString("myapp:test")
	require.NoError(t, err)

	_, err = urn1.ConformsTo(urn2)
	assert.Error(t, err)
	capError, ok := err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorPrefixMismatch, capError.Code)
}

// TEST0505: Builder with prefix
func Test0505_BuilderWithPrefix(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("custom").
		Tag("key", "value").
		Build()
	require.NoError(t, err)

	assert.Equal(t, "custom", urn.GetPrefix())
	assert.Equal(t, "custom:key=value", urn.ToString())
}

// TEST0519: Canonical string format
func Test0519_CanonicalStringFormat(t *testing.T) {
	taggedUrn, err := NewTaggedUrnFromString("cap:generate;target=thumbnail;ext=pdf")
	require.NoError(t, err)

	// Should be sorted alphabetically and have no trailing semicolon in canonical form
	assert.Equal(t, "cap:ext=pdf;generate;target=thumbnail", taggedUrn.ToString())
}

// TEST0517: Prefix required
func Test0517_PrefixRequired(t *testing.T) {
	// Missing prefix should fail
	taggedUrn, err := NewTaggedUrnFromString("generate;ext=pdf")
	assert.Nil(t, taggedUrn)
	assert.Error(t, err)
	assert.Equal(t, ErrorMissingPrefix, err.(*TaggedUrnError).Code)

	// Empty prefix should fail
	taggedUrn, err = NewTaggedUrnFromString(":generate")
	assert.Nil(t, taggedUrn)
	assert.Error(t, err)
	assert.Equal(t, ErrorEmptyPrefix, err.(*TaggedUrnError).Code)

	// Valid prefix should work
	taggedUrn, err = NewTaggedUrnFromString("cap:generate;ext=pdf")
	assert.NoError(t, err)
	assert.NotNil(t, taggedUrn)
	assert.True(t, taggedUrn.HasMarkerTag("generate"))

	// Case-insensitive prefix
	taggedUrn, err = NewTaggedUrnFromString("CAP:generate")
	assert.NoError(t, err)
	assert.True(t, taggedUrn.HasMarkerTag("generate"))
}

// TEST0518: Trailing semicolon equivalence
func Test0518_TrailingSemicolonEquivalence(t *testing.T) {
	// Both with and without trailing semicolon should be equivalent
	urn1, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	urn2, err := NewTaggedUrnFromString("cap:generate;ext=pdf;")
	require.NoError(t, err)

	// They should be equal
	assert.True(t, urn1.Equals(urn2))

	// They should have same hash
	assert.Equal(t, urn1.Hash(), urn2.Hash())

	// They should have same string representation (canonical form)
	assert.Equal(t, urn1.ToString(), urn2.ToString())

	// They should match each other
	matches1, err := urn1.ConformsTo(urn2)
	require.NoError(t, err)
	assert.True(t, matches1)

	matches2, err := urn2.ConformsTo(urn1)
	require.NoError(t, err)
	assert.True(t, matches2)
}

// TEST8700: Invalid tagged urn
func Test8700_InvalidTaggedUrn(t *testing.T) {
	taggedUrn, err := NewTaggedUrnFromString("")

	assert.Nil(t, taggedUrn)
	assert.Error(t, err)
	assert.Equal(t, ErrorInvalidFormat, err.(*TaggedUrnError).Code)
}

// TEST8701: Valueless tag parsing
func Test8701_ValuelessTagParsing(t *testing.T) {
	// Value-less tag is now valid and treated as wildcard
	taggedUrn, err := NewTaggedUrnFromString("cap:optimize")

	assert.NotNil(t, taggedUrn)
	assert.NoError(t, err)
	value, exists := taggedUrn.GetTag("optimize")
	assert.True(t, exists)
	assert.Equal(t, Present(), value)
	assert.Equal(t, "cap:optimize", taggedUrn.ToString())
}

// TEST8702: Invalid characters
func Test8702_InvalidCharacters(t *testing.T) {
	taggedUrn, err := NewTaggedUrnFromString("cap:type@invalid=value")

	assert.Nil(t, taggedUrn)
	assert.Error(t, err)
	assert.Equal(t, ErrorInvalidCharacter, err.(*TaggedUrnError).Code)
}

// TEST0520: Tag matching
func Test0520_TagMatching(t *testing.T) {
	urn, err := NewTaggedUrnFromString("cap:generate;ext=pdf;target=thumbnail")
	require.NoError(t, err)

	// Exact match
	request1, err := NewTaggedUrnFromString("cap:generate;ext=pdf;target=thumbnail")
	require.NoError(t, err)
	matches, err := urn.ConformsTo(request1)
	require.NoError(t, err)
	assert.True(t, matches)

	// Subset match
	request2, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)
	matches, err = urn.ConformsTo(request2)
	require.NoError(t, err)
	assert.True(t, matches)

	// Wildcard match
	request3, err := NewTaggedUrnFromString("cap:ext=*")
	require.NoError(t, err)
	matches, err = urn.ConformsTo(request3)
	require.NoError(t, err)
	assert.True(t, matches)

	// No match - conflicting value
	request4, err := NewTaggedUrnFromString("cap:extract")
	require.NoError(t, err)
	matches, err = urn.ConformsTo(request4)
	require.NoError(t, err)
	assert.False(t, matches)
}

// TEST0522: Missing tag handling
func Test0522_MissingTagHandling(t *testing.T) {
	// NEW SEMANTICS: Missing tag in instance means the tag doesn't exist.
	// Pattern constraints must be satisfied by instance.

	instance, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	// Pattern with tag that instance doesn't have: NO MATCH
	// Pattern ext=pdf requires instance to have ext=pdf, but instance doesn't have ext
	pattern1, err := NewTaggedUrnFromString("cap:ext=pdf")
	require.NoError(t, err)
	matches, err := instance.ConformsTo(pattern1)
	require.NoError(t, err)
	assert.False(t, matches) // Instance missing ext, pattern wants ext=pdf

	// Pattern missing tag = no constraint: MATCH
	// Instance has generate, pattern has no constraint on op
	instance2, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)
	pattern2, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)
	matches, err = instance2.ConformsTo(pattern2)
	require.NoError(t, err)
	assert.True(t, matches) // Instance has ext=pdf, pattern doesn't constrain ext

	// To match any value of a tag, use explicit ? or *
	pattern3, err := NewTaggedUrnFromString("cap:ext=?")
	require.NoError(t, err)
	matches, err = instance.ConformsTo(pattern3)
	require.NoError(t, err)
	assert.True(t, matches) // Instance missing ext, pattern doesn't care

	// * means must-have-any - instance must have the tag
	pattern4, err := NewTaggedUrnFromString("cap:ext=*")
	require.NoError(t, err)
	matches, err = instance.ConformsTo(pattern4)
	require.NoError(t, err)
	assert.False(t, matches) // Instance missing ext, pattern requires ext to be present
}

// TEST0523: Specificity
func Test0523_Specificity(t *testing.T) {
	// Six-form per-tag specificity ladder:
	//   ?x        : 0  (no constraint)
	//   x?=v      : 1  (absent OR not v)
	//   x (=x=*)  : 2  (must-have-any)
	//   x!=v      : 3  (present and not v)
	//   x=v       : 4  (must-have-this-value)
	//   !x        : 5  (must-not-have)

	urn1, err := NewTaggedUrnFromString("cap:op") // bare marker x=* -> 2
	require.NoError(t, err)

	urn2, err := NewTaggedUrnFromString("cap:op=generate") // exact -> 4
	require.NoError(t, err)

	urn3, err := NewTaggedUrnFromString("cap:op;ext=pdf") // marker(2) + exact(4) = 6
	require.NoError(t, err)

	urn4, err := NewTaggedUrnFromString("cap:?op") // ?x -> 0
	require.NoError(t, err)

	urn5, err := NewTaggedUrnFromString("cap:!op") // !x -> 5
	require.NoError(t, err)

	urn6, err := NewTaggedUrnFromString("cap:op?=generate") // x?=v -> 1
	require.NoError(t, err)

	urn7, err := NewTaggedUrnFromString("cap:op!=generate") // x!=v -> 3
	require.NoError(t, err)

	assert.Equal(t, 2, urn1.Specificity()) // x=* = 2
	assert.Equal(t, 4, urn2.Specificity()) // exact = 4
	assert.Equal(t, 6, urn3.Specificity()) // 2 + 4
	assert.Equal(t, 0, urn4.Specificity()) // ?x = 0
	assert.Equal(t, 5, urn5.Specificity()) // !x = 5
	assert.Equal(t, 1, urn6.Specificity()) // x?=v = 1
	assert.Equal(t, 3, urn7.Specificity()) // x!=v = 3

	moreSpecific, err := urn2.IsMoreSpecificThan(urn1)
	require.NoError(t, err)
	assert.True(t, moreSpecific) // exact(4) > marker(2)
}

// TEST0526: Compatibility
func Test0526_Compatibility(t *testing.T) {
	// TEST526: Compatibility now uses directional Accepts
	// General pattern (fewer tags) accepts specific instance (more tags)
	general, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	specific, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	// General pattern accepts specific instance (missing tag = no constraint)
	accepts, err := general.Accepts(specific)
	require.NoError(t, err)
	assert.True(t, accepts)

	// Specific does NOT accept general (missing tag in instance = fails pattern requirement)
	accepts, err = specific.Accepts(general)
	require.NoError(t, err)
	assert.False(t, accepts)

	// Different values: neither direction accepts
	different, err := NewTaggedUrnFromString("cap:extract;ext=pdf")
	require.NoError(t, err)

	accepts, err = specific.Accepts(different)
	require.NoError(t, err)
	assert.False(t, accepts)

	accepts, err = different.Accepts(specific)
	require.NoError(t, err)
	assert.False(t, accepts)
}

// TEST8703: Convenience methods
func Test8703_ConvenienceMethods(t *testing.T) {
	urn, err := NewTaggedUrnFromString("cap:generate;ext=pdf;output=binary;target=thumbnail")
	require.NoError(t, err)

	assert.True(t, urn.HasMarkerTag("generate"))

	target, exists := urn.GetTag("target")
	assert.True(t, exists)
	assert.Equal(t, exact("thumbnail"), target)

	format, exists := urn.GetTag("ext")
	assert.True(t, exists)
	assert.Equal(t, exact("pdf"), format)

	output, exists := urn.GetTag("output")
	assert.True(t, exists)
	assert.Equal(t, exact("binary"), output)
}

// TEST0524: Builder
func Test0524_Builder(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("cap").
		Marker("generate").
		Tag("target", "thumbnail").
		Tag("ext", "pdf").
		Tag("output", "binary").
		Build()
	require.NoError(t, err)

	assert.True(t, urn.HasMarkerTag("generate"))

	output, exists := urn.GetTag("output")
	assert.True(t, exists)
	assert.Equal(t, exact("binary"), output)
}

// TEST8704: With tag
func Test8704_WithTag(t *testing.T) {
	original, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	modified, err := original.WithTag("ext", exact("pdf"))
	require.NoError(t, err)

	assert.Equal(t, "cap:ext=pdf;generate", modified.ToString())

	// Original should be unchanged
	assert.Equal(t, "cap:generate", original.ToString())
}

// TEST8705: Without tag
func Test8705_WithoutTag(t *testing.T) {
	original, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	modified := original.WithoutTag("ext")

	assert.Equal(t, "cap:generate", modified.ToString())

	// Original should be unchanged
	assert.Equal(t, "cap:ext=pdf;generate", original.ToString())
}

// TEST0530: Wildcard tag
func Test0530_WildcardTag(t *testing.T) {
	urn, err := NewTaggedUrnFromString("cap:ext=pdf")
	require.NoError(t, err)

	wildcarded := urn.WithWildcardTag("ext")

	// Wildcard serializes as value-less tag
	assert.Equal(t, "cap:ext", wildcarded.ToString())

	// Test that wildcarded URN can match more requests
	request, err := NewTaggedUrnFromString("cap:ext=jpg")
	require.NoError(t, err)
	matches, err := urn.ConformsTo(request)
	require.NoError(t, err)
	assert.False(t, matches)

	wildcardRequest, err := NewTaggedUrnFromString("cap:ext")
	require.NoError(t, err)
	matches, err = wildcarded.ConformsTo(wildcardRequest)
	require.NoError(t, err)
	assert.True(t, matches)
}

// TEST8706: Subset
func Test8706_Subset(t *testing.T) {
	urn, err := NewTaggedUrnFromString("cap:generate;ext=pdf;output=binary;target=thumbnail;")
	require.NoError(t, err)

	subset := urn.Subset([]string{"type", "ext"})

	assert.Equal(t, "cap:ext=pdf", subset.ToString())
}

// TEST8707: Merge
func Test8707_Merge(t *testing.T) {
	urn1, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	urn2, err := NewTaggedUrnFromString("cap:ext=pdf;output=binary")
	require.NoError(t, err)

	merged, err := urn1.Merge(urn2)
	require.NoError(t, err)

	assert.Equal(t, "cap:ext=pdf;generate;output=binary", merged.ToString())
}

// TEST0529: Merge prefix mismatch
func Test0529_MergePrefixMismatch(t *testing.T) {
	urn1, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	urn2, err := NewTaggedUrnFromString("myapp:ext=pdf")
	require.NoError(t, err)

	_, err = urn1.Merge(urn2)
	assert.Error(t, err)
	capError, ok := err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorPrefixMismatch, capError.Code)
}

// TEST8708: Equality
func Test8708_Equality(t *testing.T) {
	urn1, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	urn2, err := NewTaggedUrnFromString("cap:generate") // different order
	require.NoError(t, err)

	urn3, err := NewTaggedUrnFromString("cap:generate;image")
	require.NoError(t, err)

	assert.True(t, urn1.Equals(urn2)) // order doesn't matter
	assert.False(t, urn1.Equals(urn3))
}

// TEST8709: Equality different prefix
func Test8709_EqualityDifferentPrefix(t *testing.T) {
	urn1, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	urn2, err := NewTaggedUrnFromString("myapp:generate")
	require.NoError(t, err)

	assert.False(t, urn1.Equals(urn2))
}

// TEST8710: Urn matcher
func Test8710_UrnMatcher(t *testing.T) {
	matcher := &UrnMatcher{}

	urns := []*TaggedUrn{}

	urn1, err := NewTaggedUrnFromString("cap:op")
	require.NoError(t, err)
	urns = append(urns, urn1)

	urn2, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)
	urns = append(urns, urn2)

	urn3, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)
	urns = append(urns, urn3)

	request, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	best, err := matcher.FindBestMatch(urns, request)
	require.NoError(t, err)
	require.NotNil(t, best)

	// Most specific URN that can handle the request
	assert.Equal(t, "cap:ext=pdf;generate", best.ToString())
}

// TEST8711: Urn matcher prefix mismatch
func Test8711_UrnMatcherPrefixMismatch(t *testing.T) {
	matcher := &UrnMatcher{}

	urns := []*TaggedUrn{}

	urn1, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)
	urns = append(urns, urn1)

	request, err := NewTaggedUrnFromString("myapp:generate")
	require.NoError(t, err)

	_, err = matcher.FindBestMatch(urns, request)
	assert.Error(t, err)
}

// TEST8712: J s o n serialization
func Test8712_JSONSerialization(t *testing.T) {
	original, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	data, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.NotNil(t, data)

	var decoded TaggedUrn
	err = json.Unmarshal(data, &decoded)
	assert.NoError(t, err)
	assert.True(t, original.Equals(&decoded))
}

// TEST8713: J s o n serialization with custom prefix
func Test8713_JSONSerializationWithCustomPrefix(t *testing.T) {
	original, err := NewTaggedUrnFromString("myapp:key=value")
	require.NoError(t, err)

	data, err := json.Marshal(original)
	assert.NoError(t, err)

	var decoded TaggedUrn
	err = json.Unmarshal(data, &decoded)
	assert.NoError(t, err)
	assert.True(t, original.Equals(&decoded))
	assert.Equal(t, "myapp", decoded.GetPrefix())
}

// TEST0506: Unquoted values lowercased
func Test0506_UnquotedValuesLowercased(t *testing.T) {
	// Unquoted keys AND values are normalized to lowercase.
	urn, err := NewTaggedUrnFromString("cap:ext=pdf;generate;target=thumbnail;")
	require.NoError(t, err)

	assert.True(t, urn.HasMarkerTag("generate"))

	ext, exists := urn.GetTag("ext")
	assert.True(t, exists)
	assert.Equal(t, exact("pdf"), ext)

	target, exists := urn.GetTag("target")
	assert.True(t, exists)
	assert.Equal(t, exact("thumbnail"), target)

	// Key lookup is case-insensitive: uppercase variants of `ext`
	// resolve to the same keyed tag.
	extUpper, exists := urn.GetTag("EXT")
	assert.True(t, exists)
	assert.Equal(t, exact("pdf"), extUpper)

	// Tag order in the source string does not affect canonical form.
	urn2, err := NewTaggedUrnFromString("cap:target=thumbnail;ext=pdf;generate;")
	require.NoError(t, err)
	assert.Equal(t, urn.ToString(), urn2.ToString())
	assert.True(t, urn.Equals(urn2))
}

// TEST0507: Quoted values preserve case
func Test0507_QuotedValuesPreserveCase(t *testing.T) {
	// Quoted values preserve their case
	urn, err := NewTaggedUrnFromString(`cap:key="Value With Spaces"`)
	require.NoError(t, err)
	value, exists := urn.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact("Value With Spaces"), value)

	// Key is still lowercase
	urn2, err := NewTaggedUrnFromString(`cap:KEY="Value With Spaces"`)
	require.NoError(t, err)
	value2, exists := urn2.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact("Value With Spaces"), value2)

	// Unquoted vs quoted case difference
	unquoted, err := NewTaggedUrnFromString("cap:key=UPPERCASE")
	require.NoError(t, err)
	quoted, err := NewTaggedUrnFromString(`cap:key="UPPERCASE"`)
	require.NoError(t, err)

	unquotedVal, _ := unquoted.GetTag("key")
	quotedVal, _ := quoted.GetTag("key")
	assert.Equal(t, exact("uppercase"), unquotedVal) // lowercase
	assert.Equal(t, exact("UPPERCASE"), quotedVal)   // preserved
	assert.False(t, unquoted.Equals(quoted))         // NOT equal
}

// TEST0508: Quoted value special chars
func Test0508_QuotedValueSpecialChars(t *testing.T) {
	// Semicolons in quoted values
	urn, err := NewTaggedUrnFromString(`cap:key="value;with;semicolons"`)
	require.NoError(t, err)
	value, exists := urn.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact("value;with;semicolons"), value)

	// Equals in quoted values
	urn2, err := NewTaggedUrnFromString(`cap:key="value=with=equals"`)
	require.NoError(t, err)
	value2, exists := urn2.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact("value=with=equals"), value2)

	// Spaces in quoted values
	urn3, err := NewTaggedUrnFromString(`cap:key="hello world"`)
	require.NoError(t, err)
	value3, exists := urn3.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact("hello world"), value3)
}

// TEST0509: Quoted value escape sequences
func Test0509_QuotedValueEscapeSequences(t *testing.T) {
	// Escaped quotes
	urn, err := NewTaggedUrnFromString(`cap:key="value\"quoted\""`)
	require.NoError(t, err)
	value, exists := urn.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact(`value"quoted"`), value)

	// Escaped backslashes
	urn2, err := NewTaggedUrnFromString(`cap:key="path\\file"`)
	require.NoError(t, err)
	value2, exists := urn2.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact(`path\file`), value2)

	// Mixed escapes
	urn3, err := NewTaggedUrnFromString(`cap:key="say \"hello\\world\""`)
	require.NoError(t, err)
	value3, exists := urn3.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact(`say "hello\world"`), value3)
}

// TEST0510: Mixed quoted unquoted
func Test0510_MixedQuotedUnquoted(t *testing.T) {
	urn, err := NewTaggedUrnFromString(`cap:a="Quoted";b=simple`)
	require.NoError(t, err)

	a, exists := urn.GetTag("a")
	assert.True(t, exists)
	assert.Equal(t, exact("Quoted"), a)

	b, exists := urn.GetTag("b")
	assert.True(t, exists)
	assert.Equal(t, exact("simple"), b)
}

// TEST0511: Unterminated quote error
func Test0511_UnterminatedQuoteError(t *testing.T) {
	urn, err := NewTaggedUrnFromString(`cap:key="unterminated`)
	assert.Nil(t, urn)
	assert.Error(t, err)
	urnError, ok := err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorUnterminatedQuote, urnError.Code)
}

// TEST0512: Invalid escape sequence error
func Test0512_InvalidEscapeSequenceError(t *testing.T) {
	urn, err := NewTaggedUrnFromString(`cap:key="bad\n"`)
	assert.Nil(t, urn)
	assert.Error(t, err)
	urnError, ok := err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorInvalidEscapeSequence, urnError.Code)

	// Invalid escape at end
	urn2, err := NewTaggedUrnFromString(`cap:key="bad\x"`)
	assert.Nil(t, urn2)
	assert.Error(t, err)
	urnError2, ok := err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorInvalidEscapeSequence, urnError2.Code)
}

// TEST0513: Serialization smart quoting
func Test0513_SerializationSmartQuoting(t *testing.T) {
	// Simple lowercase value - no quoting needed
	urn, err := NewTaggedUrnBuilder("cap").Tag("key", "simple").Build()
	require.NoError(t, err)
	assert.Equal(t, "cap:key=simple", urn.ToString())

	// Value with spaces - needs quoting
	urn2, err := NewTaggedUrnBuilder("cap").Tag("key", "has spaces").Build()
	require.NoError(t, err)
	assert.Equal(t, `cap:key="has spaces"`, urn2.ToString())

	// Value with semicolons - needs quoting
	urn3, err := NewTaggedUrnBuilder("cap").Tag("key", "has;semi").Build()
	require.NoError(t, err)
	assert.Equal(t, `cap:key="has;semi"`, urn3.ToString())

	// Value with uppercase - needs quoting to preserve
	urn4, err := NewTaggedUrnBuilder("cap").Tag("key", "HasUpper").Build()
	require.NoError(t, err)
	assert.Equal(t, `cap:key="HasUpper"`, urn4.ToString())

	// Value with quotes - needs quoting and escaping
	urn5, err := NewTaggedUrnBuilder("cap").Tag("key", `has"quote`).Build()
	require.NoError(t, err)
	assert.Equal(t, `cap:key="has\"quote"`, urn5.ToString())

	// Value with backslashes - needs quoting and escaping
	urn6, err := NewTaggedUrnBuilder("cap").Tag("key", `path\file`).Build()
	require.NoError(t, err)
	assert.Equal(t, `cap:key="path\\file"`, urn6.ToString())
}

// TEST0514: Round trip simple
func Test0514_RoundTripSimple(t *testing.T) {
	original := "cap:generate;ext=pdf"
	urn, err := NewTaggedUrnFromString(original)
	require.NoError(t, err)
	serialized := urn.ToString()
	reparsed, err := NewTaggedUrnFromString(serialized)
	require.NoError(t, err)
	assert.True(t, urn.Equals(reparsed))
}

// TEST0515: Round trip quoted
func Test0515_RoundTripQuoted(t *testing.T) {
	original := `cap:key="Value With Spaces"`
	urn, err := NewTaggedUrnFromString(original)
	require.NoError(t, err)
	serialized := urn.ToString()
	reparsed, err := NewTaggedUrnFromString(serialized)
	require.NoError(t, err)
	assert.True(t, urn.Equals(reparsed))
	value, exists := reparsed.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact("Value With Spaces"), value)
}

// TEST0516: Round trip escapes
func Test0516_RoundTripEscapes(t *testing.T) {
	original := `cap:key="value\"with\\escapes"`
	urn, err := NewTaggedUrnFromString(original)
	require.NoError(t, err)
	value, exists := urn.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact(`value"with\escapes`), value)
	serialized := urn.ToString()
	reparsed, err := NewTaggedUrnFromString(serialized)
	require.NoError(t, err)
	assert.True(t, urn.Equals(reparsed))
}

// TEST0521: Matching case sensitive values
func Test0521_MatchingCaseSensitiveValues(t *testing.T) {
	// Values with different case should NOT match
	urn1, err := NewTaggedUrnFromString(`cap:key="Value"`)
	require.NoError(t, err)
	urn2, err := NewTaggedUrnFromString(`cap:key="value"`)
	require.NoError(t, err)

	matches1, err := urn1.ConformsTo(urn2)
	require.NoError(t, err)
	assert.False(t, matches1)

	matches2, err := urn2.ConformsTo(urn1)
	require.NoError(t, err)
	assert.False(t, matches2)

	// Same case should match
	urn3, err := NewTaggedUrnFromString(`cap:key="Value"`)
	require.NoError(t, err)
	matches3, err := urn1.ConformsTo(urn3)
	require.NoError(t, err)
	assert.True(t, matches3)
}

// TEST0525: Builder preserves case
func Test0525_BuilderPreservesCase(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("cap").
		Tag("KEY", "ValueWithCase").
		Build()
	require.NoError(t, err)

	// Key is lowercase
	value, exists := urn.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact("ValueWithCase"), value)

	// Value case preserved, so needs quoting
	assert.Equal(t, `cap:key="ValueWithCase"`, urn.ToString())
}

// TEST0538: Has tag case sensitive
func Test0538_HasTagCaseSensitive(t *testing.T) {
	urn, err := NewTaggedUrnFromString(`cap:key="Value"`)
	require.NoError(t, err)

	// Exact case match works
	assert.True(t, urn.HasTag("key", "Value"))

	// Different case does not match
	assert.False(t, urn.HasTag("key", "value"))
	assert.False(t, urn.HasTag("key", "VALUE"))

	// Key lookup is case-insensitive
	assert.True(t, urn.HasTag("KEY", "Value"))
	assert.True(t, urn.HasTag("Key", "Value"))
}

// TEST0539: With tag preserves value
func Test0539_WithTagPreservesValue(t *testing.T) {
	urn, err := NewTaggedUrnFromTags("cap", map[string]Constraint{})
	require.NoError(t, err)
	modified, err := urn.WithTag("key", exact("ValueWithCase"))
	require.NoError(t, err)

	value, exists := modified.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact("ValueWithCase"), value)
}

// TEST0542: Semantic equivalence
func Test0542_SemanticEquivalence(t *testing.T) {
	// Unquoted and quoted simple lowercase values are equivalent
	unquoted, err := NewTaggedUrnFromString("cap:key=simple")
	require.NoError(t, err)
	quoted, err := NewTaggedUrnFromString(`cap:key="simple"`)
	require.NoError(t, err)
	assert.True(t, unquoted.Equals(quoted))

	// Both serialize the same way (unquoted)
	assert.Equal(t, "cap:key=simple", unquoted.ToString())
	assert.Equal(t, "cap:key=simple", quoted.ToString())
}

// TEST0531: Empty tagged urn
func Test0531_EmptyTaggedUrn(t *testing.T) {
	// Empty tagged URN is valid
	empty, err := NewTaggedUrnFromString("cap:")
	assert.NoError(t, err)
	assert.NotNil(t, empty)
	assert.Equal(t, "cap:", empty.ToString())

	// NEW SEMANTICS:
	// Empty PATTERN matches any INSTANCE (pattern has no constraints)
	// Empty INSTANCE only matches patterns that have no required tags

	specific, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	assert.NoError(t, err)

	// Empty instance vs specific pattern: NO MATCH
	// Pattern requires generate and ext=pdf, instance doesn't have them
	matches, err := empty.ConformsTo(specific)
	require.NoError(t, err)
	assert.False(t, matches)

	// Specific instance vs empty pattern: MATCH
	// Pattern has no constraints, instance can have anything
	matches, err = specific.ConformsTo(empty)
	require.NoError(t, err)
	assert.True(t, matches)

	// Empty instance vs empty pattern: MATCH
	matches, err = empty.ConformsTo(empty)
	require.NoError(t, err)
	assert.True(t, matches)

	// With trailing semicolon
	empty2, err := NewTaggedUrnFromString("cap:;")
	assert.NoError(t, err)
	assert.Equal(t, "cap:", empty2.ToString())
}

// TEST0532: Empty with custom prefix
func Test0532_EmptyWithCustomPrefix(t *testing.T) {
	empty, err := NewTaggedUrnFromString("myapp:")
	require.NoError(t, err)
	assert.Equal(t, "myapp", empty.GetPrefix())
	assert.Equal(t, "myapp:", empty.ToString())
}

// TEST0533: Extended character support
func Test0533_ExtendedCharacterSupport(t *testing.T) {
	// Test forward slashes and colons in tag components
	urn, err := NewTaggedUrnFromString("cap:url=https://example_org/api;path=/some/file")
	assert.NoError(t, err)
	assert.NotNil(t, urn)

	url, exists := urn.GetTag("url")
	assert.True(t, exists)
	assert.Equal(t, exact("https://example_org/api"), url)

	path, exists := urn.GetTag("path")
	assert.True(t, exists)
	assert.Equal(t, exact("/some/file"), path)

	// `=` still needs quotes; `,` stands bare
	listed, err := NewTaggedUrnFromString(`cap:list=a,b;url="https://example.org/a?b=c"`)
	require.NoError(t, err)
	assert.Equal(t, exact("https://example.org/a?b=c"), listed.Constraint("url"))
	assert.Equal(t, exact("a,b"), listed.Constraint("list"))
	assert.Equal(t, `cap:list=a,b;url="https://example.org/a?b=c"`, listed.ToString())
	_, err = NewTaggedUrnFromString("cap:url=https://example.org/a?b=c")
	assert.Error(t, err)
}

// TEST0534: Wildcard restrictions
func Test0534_WildcardRestrictions(t *testing.T) {
	// Wildcard should be rejected in keys
	invalidKey, err := NewTaggedUrnFromString("cap:*=value")
	assert.Error(t, err)
	assert.Nil(t, invalidKey)
	urnError, ok := err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorInvalidCharacter, urnError.Code)

	// Wildcard should be accepted in values
	validValue, err := NewTaggedUrnFromString("cap:key=*")
	assert.NoError(t, err)
	assert.NotNil(t, validValue)

	value, exists := validValue.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, Present(), value)
}

// TEST0535: Duplicate key rejection
func Test0535_DuplicateKeyRejection(t *testing.T) {
	// Duplicate keys should be rejected
	duplicate, err := NewTaggedUrnFromString("cap:key=value1;key=value2")
	assert.Error(t, err)
	assert.Nil(t, duplicate)
	urnError, ok := err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorDuplicateKey, urnError.Code)
}

// TEST0536: Numeric key restriction
func Test0536_NumericKeyRestriction(t *testing.T) {
	// A key begins with a letter, so neither a numeric key nor one that starts
	// with a digit is an identifier
	for _, refused := range []string{"cap:123=value", "cap:123key=value"} {
		urn, err := NewTaggedUrnFromString(refused)
		assert.Nil(t, urn)
		urnError, ok := err.(*TaggedUrnError)
		require.True(t, ok, refused)
		assert.Equal(t, ErrorInvalidCharacter, urnError.Code, refused)
	}

	// Digits after the first letter are allowed
	mixedKey1, err := NewTaggedUrnFromString("cap:key123=value")
	assert.NoError(t, err)
	assert.NotNil(t, mixedKey1)

	// Pure numeric values should be allowed
	numericValue, err := NewTaggedUrnFromString("cap:key=123")
	assert.NoError(t, err)
	assert.NotNil(t, numericValue)

	value, exists := numericValue.GetTag("key")
	assert.True(t, exists)
	assert.Equal(t, exact("123"), value)
}

// TEST0537: Empty value error
func Test0537_EmptyValueError(t *testing.T) {
	urn, err := NewTaggedUrnFromString("cap:key=")
	assert.Nil(t, urn)
	assert.Error(t, err)

	urn2, err := NewTaggedUrnFromString("cap:key=;other=value")
	assert.Nil(t, urn2)
	assert.Error(t, err)
}

// TEST0552: Matching different prefixes error
func Test0552_MatchingDifferentPrefixesError(t *testing.T) {
	// URNs with different prefixes should cause an error, not just return false
	urn1, err := NewTaggedUrnFromString("cap:test")
	require.NoError(t, err)
	urn2, err := NewTaggedUrnFromString("other:test")
	require.NoError(t, err)

	_, err = urn1.ConformsTo(urn2)
	assert.Error(t, err)

	_, err = urn1.Accepts(urn2)
	assert.Error(t, err)

	_, err = urn1.IsMoreSpecificThan(urn2)
	assert.Error(t, err)
}

// ============================================================================
// MATCHING SEMANTICS SPECIFICATION TESTS
// These 9 tests verify the exact matching semantics from RULES.md Sections 12-17
// All implementations (Rust, Go, JS, ObjC) must pass these identically
// ============================================================================

func Test0543_MatchingSemantics_Test1_ExactMatch(t *testing.T) {
	// Test 1: Exact match
	// URN:     cap:generate;ext=pdf
	// Request: cap:generate;ext=pdf
	// Result:  MATCH
	urn, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	request, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	matches, err := urn.ConformsTo(request)
	require.NoError(t, err)
	assert.True(t, matches, "Test 1: Exact match should succeed")
}

// TEST0544: Matching semantics  test2  instance missing tag
func Test0544_MatchingSemantics_Test2_InstanceMissingTag(t *testing.T) {
	// Test 2: Instance missing tag
	// Instance: cap:generate;in=media:;out=media:
	// Pattern:  cap:generate;ext=pdf
	// Result:   NO MATCH (pattern requires ext=pdf, instance doesn't have ext)
	//
	// NEW SEMANTICS: Missing tag in instance means it doesn't exist.
	// Pattern K=v requires instance to have K=v.
	instance, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	pattern, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	matches, err := instance.ConformsTo(pattern)
	require.NoError(t, err)
	assert.False(t, matches, "Test 2: Instance missing tag should NOT match when pattern requires it")

	// To accept any ext (or missing), use pattern with ext=?
	patternOptional, err := NewTaggedUrnFromString("cap:generate;ext=?")
	require.NoError(t, err)
	matches, err = instance.ConformsTo(patternOptional)
	require.NoError(t, err)
	assert.True(t, matches, "Pattern with ext=? should match instance without ext")
}

// TEST0545: Matching semantics  test3  urn has extra tag
func Test0545_MatchingSemantics_Test3_UrnHasExtraTag(t *testing.T) {
	// Test 3: URN has extra tag
	// URN:     cap:generate;ext=pdf;version=2
	// Request: cap:generate;ext=pdf
	// Result:  MATCH (request doesn't constrain version)
	urn, err := NewTaggedUrnFromString("cap:generate;ext=pdf;version=2")
	require.NoError(t, err)

	request, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	matches, err := urn.ConformsTo(request)
	require.NoError(t, err)
	assert.True(t, matches, "Test 3: URN with extra tag should match")
}

// TEST0546: Matching semantics  test4  request has wildcard
func Test0546_MatchingSemantics_Test4_RequestHasWildcard(t *testing.T) {
	// Test 4: Request has wildcard
	// URN:     cap:generate;ext=pdf
	// Request: cap:generate;ext=*
	// Result:  MATCH (request accepts any ext)
	urn, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	request, err := NewTaggedUrnFromString("cap:generate;ext=*")
	require.NoError(t, err)

	matches, err := urn.ConformsTo(request)
	require.NoError(t, err)
	assert.True(t, matches, "Test 4: Request wildcard should match")
}

// TEST0547: Matching semantics  test5  urn has wildcard
func Test0547_MatchingSemantics_Test5_UrnHasWildcard(t *testing.T) {
	// An instance's wildcard promises presence, not the value asked for:
	// "some ext" does not satisfy ext=pdf, and a pdf satisfies "some ext".
	urn, err := NewTaggedUrnFromString("cap:generate;ext=*")
	require.NoError(t, err)

	request, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	matches, err := urn.ConformsTo(request)
	require.NoError(t, err)
	assert.False(t, matches, "some ext does not satisfy ext=pdf")
	matches, err = request.ConformsTo(urn)
	require.NoError(t, err)
	assert.True(t, matches, "ext=pdf satisfies some ext")
}

// TEST0548: Matching semantics  test6  value mismatch
func Test0548_MatchingSemantics_Test6_ValueMismatch(t *testing.T) {
	// Test 6: Value mismatch
	// URN:     cap:generate;ext=pdf
	// Request: cap:generate;ext=docx
	// Result:  NO MATCH
	urn, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	request, err := NewTaggedUrnFromString("cap:generate;ext=docx")
	require.NoError(t, err)

	matches, err := urn.ConformsTo(request)
	require.NoError(t, err)
	assert.False(t, matches, "Test 6: Value mismatch should not match")
}

// TEST0549: Matching semantics  test7  pattern has extra tag
func Test0549_MatchingSemantics_Test7_PatternHasExtraTag(t *testing.T) {
	// Test 7: Pattern has extra tag that instance doesn't have
	// Instance: cap:generate-thumbnail;out="media:binary"
	// Pattern:  cap:generate-thumbnail;out="media:binary";ext=wav
	// Result:   NO MATCH (pattern requires ext=wav, instance doesn't have ext)
	//
	// NEW SEMANTICS: Pattern K=v requires instance to have K=v
	instance, err := NewTaggedUrnFromString(`cap:generate-thumbnail;out="media:binary"`)
	require.NoError(t, err)

	pattern, err := NewTaggedUrnFromString(`cap:generate-thumbnail;out="media:binary";ext=wav`)
	require.NoError(t, err)

	matches, err := instance.ConformsTo(pattern)
	require.NoError(t, err)
	assert.False(t, matches, "Test 7: Instance missing ext should NOT match when pattern requires ext=wav")

	// Instance vs pattern that doesn't constrain ext: MATCH
	patternNoExt, err := NewTaggedUrnFromString(`cap:generate-thumbnail;out="media:binary"`)
	require.NoError(t, err)
	matches, err = instance.ConformsTo(patternNoExt)
	require.NoError(t, err)
	assert.True(t, matches)
}

// TEST0550: Matching semantics  test8  empty pattern matches anything
func Test0550_MatchingSemantics_Test8_EmptyPatternMatchesAnything(t *testing.T) {
	// Test 8: Empty PATTERN matches any INSTANCE
	// Instance: cap:generate;ext=pdf
	// Pattern:  cap:
	// Result:   MATCH (pattern has no constraints)
	//
	// NEW SEMANTICS: Empty pattern = no constraints = matches any instance
	// But empty instance only matches patterns that don't require tags
	instance, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)

	emptyPattern, err := NewTaggedUrnFromString("cap:")
	require.NoError(t, err)

	matches, err := instance.ConformsTo(emptyPattern)
	require.NoError(t, err)
	assert.True(t, matches, "Test 8: Any instance should match empty pattern")

	// Empty instance vs pattern with requirements: NO MATCH
	emptyInstance, err := NewTaggedUrnFromString("cap:")
	require.NoError(t, err)
	pattern, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)
	matches, err = emptyInstance.ConformsTo(pattern)
	require.NoError(t, err)
	assert.False(t, matches, "Empty instance should NOT match pattern with requirements")
}

// TEST0551: Matching semantics  test9  cross dimension constraints
func Test0551_MatchingSemantics_Test9_CrossDimensionConstraints(t *testing.T) {
	// Test 9: Cross-dimension constraints
	// Instance: cap:generate;in=media:;out=media:
	// Pattern:  cap:ext=pdf
	// Result:   NO MATCH (pattern requires ext=pdf, instance doesn't have ext)
	//
	// NEW SEMANTICS: Pattern K=v requires instance to have K=v
	instance, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	pattern, err := NewTaggedUrnFromString("cap:ext=pdf")
	require.NoError(t, err)

	matches, err := instance.ConformsTo(pattern)
	require.NoError(t, err)
	assert.False(t, matches, "Test 9: Instance without ext should NOT match pattern requiring ext")

	// Instance with ext vs pattern with different tag only: MATCH
	instance2, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)
	pattern2, err := NewTaggedUrnFromString("cap:ext=pdf")
	require.NoError(t, err)
	matches, err = instance2.ConformsTo(pattern2)
	require.NoError(t, err)
	assert.True(t, matches, "Instance with ext=pdf should match pattern requiring ext=pdf")
}

// ============================================================================
// VALUE-LESS TAG TESTS
// Value-less tags are equivalent to wildcard tags (key=*)
// ============================================================================

func Test0553_ValuelessTagParsingSingle(t *testing.T) {
	// Single value-less tag
	urn, err := NewTaggedUrnFromString("cap:optimize")
	require.NoError(t, err)

	value, exists := urn.GetTag("optimize")
	assert.True(t, exists)
	assert.Equal(t, Present(), value)
	// Serializes as value-less (no =*)
	assert.Equal(t, "cap:optimize", urn.ToString())
}

// TEST0554: Valueless tag parsing multiple
func Test0554_ValuelessTagParsingMultiple(t *testing.T) {
	// Multiple value-less tags
	urn, err := NewTaggedUrnFromString("cap:fast;optimize;secure")
	require.NoError(t, err)

	fast, exists := urn.GetTag("fast")
	assert.True(t, exists)
	assert.Equal(t, Present(), fast)

	optimize, exists := urn.GetTag("optimize")
	assert.True(t, exists)
	assert.Equal(t, Present(), optimize)

	secure, exists := urn.GetTag("secure")
	assert.True(t, exists)
	assert.Equal(t, Present(), secure)

	// Serializes alphabetically as value-less
	assert.Equal(t, "cap:fast;optimize;secure", urn.ToString())
}

// TEST0555: Valueless tag mixed with valued
func Test0555_ValuelessTagMixedWithValued(t *testing.T) {
	// Mix of value-less and valued tags
	urn, err := NewTaggedUrnFromString("cap:generate;optimize;ext=pdf;secure")
	require.NoError(t, err)

	assert.True(t, urn.HasMarkerTag("generate"))

	optimize, exists := urn.GetTag("optimize")
	assert.True(t, exists)
	assert.Equal(t, Present(), optimize)

	ext, exists := urn.GetTag("ext")
	assert.True(t, exists)
	assert.Equal(t, exact("pdf"), ext)

	secure, exists := urn.GetTag("secure")
	assert.True(t, exists)
	assert.Equal(t, Present(), secure)

	// Serializes alphabetically
	assert.Equal(t, "cap:ext=pdf;generate;optimize;secure", urn.ToString())
}

// TEST0556: Valueless tag at end
func Test0556_ValuelessTagAtEnd(t *testing.T) {
	// Value-less tag at the end (no trailing semicolon)
	urn, err := NewTaggedUrnFromString("cap:generate;optimize")
	require.NoError(t, err)

	assert.True(t, urn.HasMarkerTag("generate"))

	optimize, exists := urn.GetTag("optimize")
	assert.True(t, exists)
	assert.Equal(t, Present(), optimize)

	assert.Equal(t, "cap:generate;optimize", urn.ToString())
}

// TEST0557: Valueless tag equivalence to wildcard
func Test0557_ValuelessTagEquivalenceToWildcard(t *testing.T) {
	// Value-less tag is equivalent to explicit wildcard
	valueless, err := NewTaggedUrnFromString("cap:ext")
	require.NoError(t, err)

	wildcard, err := NewTaggedUrnFromString("cap:ext=*")
	require.NoError(t, err)

	assert.True(t, valueless.Equals(wildcard))
	// Both serialize to value-less form
	assert.Equal(t, "cap:ext", valueless.ToString())
	assert.Equal(t, "cap:ext", wildcard.ToString())
}

// TEST0558: Valueless tag matching
func Test0558_ValuelessTagMatching(t *testing.T) {
	// A valueless tag promises presence, not a value. Reading `ext` as
	// "whatever the pattern wants" made `ext` and `ext=pdf` equivalent and
	// refinement non-transitive; refinement is inclusion of what each form
	// allows (tagged-urn formal, `tagMatch_iff_allows`).
	//
	// It is kept so this path is not taken again: with `ext` equivalent to both
	// `ext=pdf` and `ext=docx`, equivalence was not transitive, and alias lookup and
	// stream matching, which use it as "the same tag set", matched one for the other
	// (tagged-urn formal, marker_is_not_exact).
	urn, err := NewTaggedUrnFromString("cap:generate;ext")
	require.NoError(t, err)

	requestPdf, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)
	requestDocx, err := NewTaggedUrnFromString("cap:generate;ext=docx")
	require.NoError(t, err)

	matches, err := urn.ConformsTo(requestPdf)
	require.NoError(t, err)
	assert.False(t, matches, "some ext is not a promise of pdf")

	matches, err = urn.ConformsTo(requestDocx)
	require.NoError(t, err)
	assert.False(t, matches, "some ext is not a promise of docx")

	matches, err = requestPdf.ConformsTo(urn)
	require.NoError(t, err)
	assert.True(t, matches, "a pdf is some ext")

	equiv, err := urn.IsEquivalent(requestPdf)
	require.NoError(t, err)
	assert.False(t, equiv, "ext and ext=pdf are different tag sets")
}

// TEST0559: Valueless tag in pattern
func Test0559_ValuelessTagInPattern(t *testing.T) {
	// Pattern with value-less tag (K=*) requires instance to have the tag
	pattern, err := NewTaggedUrnFromString("cap:generate;ext")
	require.NoError(t, err)

	instancePdf, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)
	instanceDocx, err := NewTaggedUrnFromString("cap:generate;ext=docx")
	require.NoError(t, err)
	instanceMissing, err := NewTaggedUrnFromString("cap:generate")
	require.NoError(t, err)

	// NEW SEMANTICS: K=* (valueless tag) means must-have-any
	matches, err := instancePdf.ConformsTo(pattern)
	require.NoError(t, err)
	assert.True(t, matches) // Has ext=pdf

	matches, err = instanceDocx.ConformsTo(pattern)
	require.NoError(t, err)
	assert.True(t, matches) // Has ext=docx

	matches, err = instanceMissing.ConformsTo(pattern)
	require.NoError(t, err)
	assert.False(t, matches) // Missing ext, pattern requires it

	// To accept missing ext, use ? instead
	patternOptional, err := NewTaggedUrnFromString("cap:generate;ext=?")
	require.NoError(t, err)
	matches, err = instanceMissing.ConformsTo(patternOptional)
	require.NoError(t, err)
	assert.True(t, matches)
}

// TEST0560: Valueless tag specificity
func Test0560_ValuelessTagSpecificity(t *testing.T) {
	// Six-form ladder: ?x=0, x?=v=1, x=*=2, x!=v=3, x=v=4, !x=5.
	urn1, err := NewTaggedUrnFromString("cap:generate") // 1 marker (=*)
	require.NoError(t, err)
	urn2, err := NewTaggedUrnFromString("cap:generate;optimize") // 2 markers
	require.NoError(t, err)
	urn3, err := NewTaggedUrnFromString("cap:generate;ext=pdf") // marker + exact
	require.NoError(t, err)

	assert.Equal(t, 2, urn1.Specificity()) // 1 marker = 2
	assert.Equal(t, 4, urn2.Specificity()) // 2 markers = 2 + 2 = 4
	assert.Equal(t, 6, urn3.Specificity()) // 1 marker + 1 exact = 2 + 4 = 6
}

// TEST0561: Valueless tag roundtrip
func Test0561_ValuelessTagRoundtrip(t *testing.T) {
	// Round-trip parsing and serialization
	original := "cap:ext=pdf;generate;optimize;secure"
	urn, err := NewTaggedUrnFromString(original)
	require.NoError(t, err)
	serialized := urn.ToString()
	reparsed, err := NewTaggedUrnFromString(serialized)
	require.NoError(t, err)
	assert.True(t, urn.Equals(reparsed))
	assert.Equal(t, original, serialized)
}

// TEST0562: Valueless tag case normalization
func Test0562_ValuelessTagCaseNormalization(t *testing.T) {
	// Value-less tags are normalized to lowercase like other keys
	urn, err := NewTaggedUrnFromString("cap:OPTIMIZE;Fast;SECURE")
	require.NoError(t, err)

	optimize, exists := urn.GetTag("optimize")
	assert.True(t, exists)
	assert.Equal(t, Present(), optimize)

	fast, exists := urn.GetTag("fast")
	assert.True(t, exists)
	assert.Equal(t, Present(), fast)

	secure, exists := urn.GetTag("secure")
	assert.True(t, exists)
	assert.Equal(t, Present(), secure)

	assert.Equal(t, "cap:fast;optimize;secure", urn.ToString())
}

// TEST0563: Empty value still error
func Test0563_EmptyValueStillError(t *testing.T) {
	// Empty value with = is still an error (different from value-less)
	urn, err := NewTaggedUrnFromString("cap:key=")
	assert.Nil(t, urn)
	assert.Error(t, err)

	urn2, err := NewTaggedUrnFromString("cap:key=;other=value")
	assert.Nil(t, urn2)
	assert.Error(t, err)
}

// TEST0564: Valueless tag compatibility
func Test0564_ValuelessTagCompatibility(t *testing.T) {
	// TEST564: Value-less tag (ext=*) accepts any specific value
	pattern, err := NewTaggedUrnFromString("cap:generate;ext")
	require.NoError(t, err)
	instance1, err := NewTaggedUrnFromString("cap:generate;ext=pdf")
	require.NoError(t, err)
	instance2, err := NewTaggedUrnFromString("cap:generate;ext=docx")
	require.NoError(t, err)

	// Pattern with wildcard tag accepts specific instances
	accepts, err := pattern.Accepts(instance1)
	require.NoError(t, err)
	assert.True(t, accepts)

	accepts, err = pattern.Accepts(instance2)
	require.NoError(t, err)
	assert.True(t, accepts)

	// Two different specific values: neither accepts the other
	accepts, err = instance1.Accepts(instance2)
	require.NoError(t, err)
	assert.False(t, accepts)

	accepts, err = instance2.Accepts(instance1)
	require.NoError(t, err)
	assert.False(t, accepts)
}

// TEST0565: Valueless numeric key still rejected
func Test0565_ValuelessNumericKeyStillRejected(t *testing.T) {
	// A value-less tag's key is an identifier too, so it begins with a letter
	for _, refused := range []string{"cap:123", "cap:generate;456"} {
		urn, err := NewTaggedUrnFromString(refused)
		assert.Nil(t, urn)
		urnError, ok := err.(*TaggedUrnError)
		require.True(t, ok, refused)
		assert.Equal(t, ErrorInvalidCharacter, urnError.Code, refused)
	}
}

// TEST0566: Whitespace in input rejected
func Test0566_WhitespaceInInputRejected(t *testing.T) {
	// Leading whitespace fails hard
	urn, err := NewTaggedUrnFromString(" cap:test")
	assert.Nil(t, urn)
	assert.Error(t, err)
	urnError, ok := err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorWhitespaceInInput, urnError.Code)

	// Trailing whitespace fails hard
	urn, err = NewTaggedUrnFromString("cap:in=media:;out=media:;test ")
	assert.Nil(t, urn)
	assert.Error(t, err)
	urnError, ok = err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorWhitespaceInInput, urnError.Code)

	// Both leading and trailing whitespace fails hard
	urn, err = NewTaggedUrnFromString(" cap:in=media:;out=media:;test ")
	assert.Nil(t, urn)
	assert.Error(t, err)
	urnError, ok = err.(*TaggedUrnError)
	assert.True(t, ok)
	assert.Equal(t, ErrorWhitespaceInInput, urnError.Code)

	// Tab and newline also count as whitespace
	urn, err = NewTaggedUrnFromString("\tcap:test")
	assert.Nil(t, urn)
	assert.Error(t, err)

	urn, err = NewTaggedUrnFromString("cap:in=media:;out=media:;test\n")
	assert.Nil(t, urn)
	assert.Error(t, err)

	// Clean input works
	urn, err = NewTaggedUrnFromString("cap:test")
	assert.NoError(t, err)
	assert.NotNil(t, urn)
	assert.True(t, urn.HasMarkerTag("test"))
}

// ============================================================================
// NEW SEMANTICS TESTS: ? (unspecified) and ! (must-not-have)
// ============================================================================

func Test0567_UnspecifiedQuestionMarkParsing(t *testing.T) {
	// ? parses as unspecified
	urn, err := NewTaggedUrnFromString("cap:ext=?")
	require.NoError(t, err)

	value, exists := urn.GetTag("ext")
	assert.True(t, exists)
	assert.Equal(t, Unconstrained(), value)
	// All three input aliases (?x, x?, x=?) parse to the constraint
	// unconstrained and serialize as the canonical prefix form `?x`.
	assert.Equal(t, "cap:?ext", urn.ToString())
}

// TEST0568: Must not have exclamation parsing
func Test0568_MustNotHaveExclamationParsing(t *testing.T) {
	urn, err := NewTaggedUrnFromString("cap:ext=!")
	require.NoError(t, err)

	value, exists := urn.GetTag("ext")
	assert.True(t, exists)
	assert.Equal(t, Absent(), value)
	// All three input aliases (!x, x!, x=!) parse to the constraint
	// absent and serialize as the canonical prefix form `!x`.
	assert.Equal(t, "cap:!ext", urn.ToString())
}

// TEST0569: Question mark pattern matches anything
func Test0569_QuestionMarkPatternMatchesAnything(t *testing.T) {
	// Pattern with K=? matches any instance (with or without K)
	pattern, err := NewTaggedUrnFromString("cap:ext=?")
	require.NoError(t, err)

	instancePdf, _ := NewTaggedUrnFromString("cap:ext=pdf")
	instanceDocx, _ := NewTaggedUrnFromString("cap:ext=docx")
	instanceMissing, _ := NewTaggedUrnFromString("cap:")
	instanceWildcard, _ := NewTaggedUrnFromString("cap:ext=*")
	instanceMustNot, _ := NewTaggedUrnFromString("cap:ext=!")

	matches, _ := instancePdf.ConformsTo(pattern)
	assert.True(t, matches, "ext=pdf should match ext=?")

	matches, _ = instanceDocx.ConformsTo(pattern)
	assert.True(t, matches, "ext=docx should match ext=?")

	matches, _ = instanceMissing.ConformsTo(pattern)
	assert.True(t, matches, "(no ext) should match ext=?")

	matches, _ = instanceWildcard.ConformsTo(pattern)
	assert.True(t, matches, "ext=* should match ext=?")

	matches, _ = instanceMustNot.ConformsTo(pattern)
	assert.True(t, matches, "ext=! should match ext=?")
}

// TEST0570: Question mark in instance
func Test0570_QuestionMarkInInstance(t *testing.T) {
	// An instance with K=? promises nothing about K, so it satisfies exactly
	// the patterns that ask for nothing. Satisfying every pattern made
	// refinement non-transitive: missing ⪯ ?k ⪯ k=v, yet missing ⋠ k=v.
	instance, err := NewTaggedUrnFromString("cap:ext=?")
	require.NoError(t, err)

	patternPdf, _ := NewTaggedUrnFromString("cap:ext=pdf")
	patternWildcard, _ := NewTaggedUrnFromString("cap:ext=*")
	patternMustNot, _ := NewTaggedUrnFromString("cap:ext=!")
	patternQuestion, _ := NewTaggedUrnFromString("cap:ext=?")
	patternMissing, _ := NewTaggedUrnFromString("cap:")

	matches, _ := instance.ConformsTo(patternPdf)
	assert.False(t, matches, "ext=? promises no pdf")

	matches, _ = instance.ConformsTo(patternWildcard)
	assert.False(t, matches, "ext=? promises no presence")

	matches, _ = instance.ConformsTo(patternMustNot)
	assert.False(t, matches, "ext=? promises no absence")

	matches, _ = instance.ConformsTo(patternQuestion)
	assert.True(t, matches, "ext=? should match ext=?")

	matches, _ = instance.ConformsTo(patternMissing)
	assert.True(t, matches, "ext=? should match (no ext)")
}

// TEST0571: Must not have pattern requires absent
func Test0571_MustNotHavePatternRequiresAbsent(t *testing.T) {
	// Pattern with K=! requires the instance to SAY K is absent: a key an
	// instance does not mention is not a promise that it is absent.
	pattern, err := NewTaggedUrnFromString("cap:ext=!")
	require.NoError(t, err)

	instanceMissing, _ := NewTaggedUrnFromString("cap:")
	instancePdf, _ := NewTaggedUrnFromString("cap:ext=pdf")
	instanceWildcard, _ := NewTaggedUrnFromString("cap:ext=*")
	instanceMustNot, _ := NewTaggedUrnFromString("cap:ext=!")

	matches, _ := instanceMissing.ConformsTo(pattern)
	assert.False(t, matches, "(no ext) does not promise ext is absent")

	matches, _ = instancePdf.ConformsTo(pattern)
	assert.False(t, matches, "ext=pdf should NOT match ext=!")

	matches, _ = instanceWildcard.ConformsTo(pattern)
	assert.False(t, matches, "ext=* should NOT match ext=!")

	matches, _ = instanceMustNot.ConformsTo(pattern)
	assert.True(t, matches, "ext=! should match ext=!")
}

// TEST0572: Must not have in instance
func Test0572_MustNotHaveInInstance(t *testing.T) {
	// Instance with K=! conflicts with patterns requiring K
	instance, err := NewTaggedUrnFromString("cap:ext=!")
	require.NoError(t, err)

	patternPdf, _ := NewTaggedUrnFromString("cap:ext=pdf")
	patternWildcard, _ := NewTaggedUrnFromString("cap:ext=*")
	patternMustNot, _ := NewTaggedUrnFromString("cap:ext=!")
	patternQuestion, _ := NewTaggedUrnFromString("cap:ext=?")
	patternMissing, _ := NewTaggedUrnFromString("cap:")

	matches, _ := instance.ConformsTo(patternPdf)
	assert.False(t, matches, "ext=! should NOT match ext=pdf")

	matches, _ = instance.ConformsTo(patternWildcard)
	assert.False(t, matches, "ext=! should NOT match ext=*")

	matches, _ = instance.ConformsTo(patternMustNot)
	assert.True(t, matches, "ext=! should match ext=!")

	matches, _ = instance.ConformsTo(patternQuestion)
	assert.True(t, matches, "ext=! should match ext=?")

	matches, _ = instance.ConformsTo(patternMissing)
	assert.True(t, matches, "ext=! should match (no ext)")
}

// TEST0573: Full cross product matching
func Test0573_FullCrossProductMatching(t *testing.T) {
	// Comprehensive test of all instance/pattern combinations
	check := func(instance, pattern string, expected bool, msg string) {
		inst, err := NewTaggedUrnFromString(instance)
		require.NoError(t, err)
		patt, err := NewTaggedUrnFromString(pattern)
		require.NoError(t, err)
		matches, err := inst.ConformsTo(patt)
		require.NoError(t, err)
		assert.Equal(t, expected, matches, "%s: instance=%s, pattern=%s", msg, instance, pattern)
	}

	// Instance missing, Pattern variations
	check("cap:", "cap:", true, "(none)/(none)")
	check("cap:", "cap:k=?", true, "(none)/K=?")
	check("cap:", "cap:k=!", false, "(none)/K=!")
	check("cap:", "cap:k", false, "(none)/K=*")
	check("cap:", "cap:k=v", false, "(none)/K=v")

	// Instance K=?, Pattern variations
	check("cap:k=?", "cap:", true, "K=?/(none)")
	check("cap:k=?", "cap:k=?", true, "K=?/K=?")
	check("cap:k=?", "cap:k=!", false, "K=?/K=!")
	check("cap:k=?", "cap:k", false, "K=?/K=*")
	check("cap:k=?", "cap:k=v", false, "K=?/K=v")

	// Instance K=!, Pattern variations
	check("cap:k=!", "cap:", true, "K=!/(none)")
	check("cap:k=!", "cap:k=?", true, "K=!/K=?")
	check("cap:k=!", "cap:k=!", true, "K=!/K=!")
	check("cap:k=!", "cap:k", false, "K=!/K=*")
	check("cap:k=!", "cap:k=v", false, "K=!/K=v")

	// Instance K=*, Pattern variations
	check("cap:k", "cap:", true, "K=*/(none)")
	check("cap:k", "cap:k=?", true, "K=*/K=?")
	check("cap:k", "cap:k=!", false, "K=*/K=!")
	check("cap:k", "cap:k", true, "K=*/K=*")
	check("cap:k", "cap:k=v", false, "K=*/K=v")

	// Instance K=v, Pattern variations
	check("cap:k=v", "cap:", true, "K=v/(none)")
	check("cap:k=v", "cap:k=?", true, "K=v/K=?")
	check("cap:k=v", "cap:k=!", false, "K=v/K=!")
	check("cap:k=v", "cap:k", true, "K=v/K=*")
	check("cap:k=v", "cap:k=v", true, "K=v/K=v")
	check("cap:k=v", "cap:k=w", false, "K=v/K=w")
}

// TEST0574: Mixed special values
func Test0574_MixedSpecialValues(t *testing.T) {
	// Test URNs with multiple special values
	pattern, err := NewTaggedUrnFromString("cap:required;optional=?;forbidden=!;exact=pdf")
	require.NoError(t, err)

	// Instance that satisfies all constraints — including stating that the
	// forbidden key is absent, which leaving it out does not promise.
	goodInstance, _ := NewTaggedUrnFromString("cap:required=yes;optional=maybe;forbidden=!;exact=pdf")
	matches, _ := goodInstance.ConformsTo(pattern)
	assert.True(t, matches)
	silentOnForbidden, _ := NewTaggedUrnFromString("cap:required=yes;optional=maybe;exact=pdf")
	matches, _ = silentOnForbidden.ConformsTo(pattern)
	assert.False(t, matches)

	// Instance missing required tag
	missingRequired, _ := NewTaggedUrnFromString("cap:optional=maybe;exact=pdf")
	matches, _ = missingRequired.ConformsTo(pattern)
	assert.False(t, matches)

	// Instance has forbidden tag
	hasForbidden, _ := NewTaggedUrnFromString("cap:required=yes;forbidden=oops;exact=pdf")
	matches, _ = hasForbidden.ConformsTo(pattern)
	assert.False(t, matches)

	// Instance with wrong exact value
	wrongExact, _ := NewTaggedUrnFromString("cap:required=yes;exact=doc")
	matches, _ = wrongExact.ConformsTo(pattern)
	assert.False(t, matches)
}

// TEST0575: Serialization round trip special values
func Test0575_SerializationRoundTripSpecialValues(t *testing.T) {
	// All special values round-trip correctly
	originals := []string{
		"cap:ext=?",
		"cap:ext=!",
		"cap:ext", // * serializes as valueless
		"cap:a=?;b=!;c;d=exact",
	}

	for _, original := range originals {
		urn, err := NewTaggedUrnFromString(original)
		require.NoError(t, err, "Failed to parse: %s", original)
		serialized := urn.ToString()
		reparsed, err := NewTaggedUrnFromString(serialized)
		require.NoError(t, err, "Failed to reparse: %s", serialized)
		assert.True(t, urn.Equals(reparsed), "Round-trip failed for: %s", original)
	}
}

// TEST0576: Compatibility with special values
func Test0576_CompatibilityWithSpecialValues(t *testing.T) {
	// TEST576: Compatibility via bidirectional accepts
	mustNot, _ := NewTaggedUrnFromString("cap:ext=!")
	mustHave, _ := NewTaggedUrnFromString("cap:ext=*")
	specific, _ := NewTaggedUrnFromString("cap:ext=pdf")
	unspecified, _ := NewTaggedUrnFromString("cap:ext=?")
	missing, _ := NewTaggedUrnFromString("cap:")

	// Helper: bidirectional accepts = compatible
	biAccepts := func(a, b *TaggedUrn) bool {
		fwd, _ := a.Accepts(b)
		rev, _ := b.Accepts(a)
		return fwd || rev
	}

	// ! vs *: neither direction accepts (absent vs present)
	assert.False(t, biAccepts(mustNot, mustHave))

	// ! vs specific: neither direction accepts
	assert.False(t, biAccepts(mustNot, specific))

	// ! vs ?: ? accepts anything in either direction
	assert.True(t, biAccepts(mustNot, unspecified))

	// ! vs missing: ! accepts missing (absent)
	assert.True(t, biAccepts(mustNot, missing))

	// ! vs !: both want absent, accepts each other
	assert.True(t, biAccepts(mustNot, mustNot))

	// * vs specific: * accepts specific
	assert.True(t, biAccepts(mustHave, specific))

	// * vs *: both accept each other
	assert.True(t, biAccepts(mustHave, mustHave))

	// ? vs everything: ? accepts anything
	assert.True(t, biAccepts(unspecified, mustNot))
	assert.True(t, biAccepts(unspecified, mustHave))
	assert.True(t, biAccepts(unspecified, specific))
	assert.True(t, biAccepts(unspecified, unspecified))
	assert.True(t, biAccepts(unspecified, missing))
}

// TEST0577: Specificity with special values
func Test0577_SpecificityWithSpecialValues(t *testing.T) {
	// Six-form ladder: ?x=0, x?=v=1, x=*=2, x!=v=3, x=v=4, !x=5.
	exact, _ := NewTaggedUrnFromString("cap:a=x;b=y;c=z")    // 3 * 4 = 12
	mustHave, _ := NewTaggedUrnFromString("cap:a;b;c")       // 3 * 2 = 6
	mustNotUrn, _ := NewTaggedUrnFromString("cap:!a;!b;!c")  // 3 * 5 = 15
	unspecified, _ := NewTaggedUrnFromString("cap:?a;?b;?c") // 3 * 0 = 0
	// mixed: a=x (4) + b (2) + !c (5) + ?d (0) = 11
	mixed, _ := NewTaggedUrnFromString("cap:!c;?d;a=x;b")

	assert.Equal(t, 12, exact.Specificity())
	assert.Equal(t, 6, mustHave.Specificity())
	assert.Equal(t, 15, mustNotUrn.Specificity())
	assert.Equal(t, 0, unspecified.Specificity())
	assert.Equal(t, 11, mixed.Specificity())

	// Five-tuple counts: (must_not_have, exact, present_not_value,
	// must_have_any, absent_or_not_value).
	mn, e, pnv, mha, anv := exact.SpecificityTuple()
	assert.Equal(t, 0, mn)
	assert.Equal(t, 3, e)
	assert.Equal(t, 0, pnv)
	assert.Equal(t, 0, mha)
	assert.Equal(t, 0, anv)

	mn, e, pnv, mha, anv = mustHave.SpecificityTuple()
	assert.Equal(t, 0, mn)
	assert.Equal(t, 0, e)
	assert.Equal(t, 0, pnv)
	assert.Equal(t, 3, mha)
	assert.Equal(t, 0, anv)

	mn, e, pnv, mha, anv = mustNotUrn.SpecificityTuple()
	assert.Equal(t, 3, mn)
	assert.Equal(t, 0, e)
	assert.Equal(t, 0, pnv)
	assert.Equal(t, 0, mha)
	assert.Equal(t, 0, anv)

	mn, e, pnv, mha, anv = unspecified.SpecificityTuple()
	assert.Equal(t, 0, mn)
	assert.Equal(t, 0, e)
	assert.Equal(t, 0, pnv)
	assert.Equal(t, 0, mha)
	assert.Equal(t, 0, anv)

	mn, e, pnv, mha, anv = mixed.SpecificityTuple()
	assert.Equal(t, 1, mn)
	assert.Equal(t, 1, e)
	assert.Equal(t, 0, pnv)
	assert.Equal(t, 1, mha)
	assert.Equal(t, 0, anv)
}

// =========================================================================
// ORDER-THEORETIC RELATIONS: IsEquivalent, IsComparable
// =========================================================================

// TEST0578: Equivalent URNs with identical tag sets
func Test0578_EquivalentIdenticalTags(t *testing.T) {
	a, _ := NewTaggedUrnFromString("cap:generate;ext=pdf")
	b, _ := NewTaggedUrnFromString("cap:ext=pdf;generate") // same tags, different order
	equiv, err := a.IsEquivalent(b)
	require.NoError(t, err)
	assert.True(t, equiv)
	equiv, err = b.IsEquivalent(a) // symmetric
	require.NoError(t, err)
	assert.True(t, equiv)
}

// TEST0579: Non-equivalent URNs where one is more specific
func Test0579_NotEquivalentWhenOneMoreSpecific(t *testing.T) {
	general, _ := NewTaggedUrnFromString("media:")
	specific, _ := NewTaggedUrnFromString("media:pdf")
	equiv, err := general.IsEquivalent(specific)
	require.NoError(t, err)
	assert.False(t, equiv)
	equiv, err = specific.IsEquivalent(general)
	require.NoError(t, err)
	assert.False(t, equiv)
}

// TEST0580: Comparable URNs on the same specialization chain
func Test0580_ComparableSpecializationChain(t *testing.T) {
	general, _ := NewTaggedUrnFromString("media:")
	specific, _ := NewTaggedUrnFromString("media:pdf")
	comp, err := general.IsComparable(specific)
	require.NoError(t, err)
	assert.True(t, comp)
	comp, err = specific.IsComparable(general) // symmetric
	require.NoError(t, err)
	assert.True(t, comp)
}

// TEST0581: Incomparable URNs in different branches of the lattice
func Test0581_IncomparableDifferentBranches(t *testing.T) {
	pdf, _ := NewTaggedUrnFromString("media:pdf")
	txt, _ := NewTaggedUrnFromString("media:enc=utf-8;txt")
	comp, err := pdf.IsComparable(txt)
	require.NoError(t, err)
	assert.False(t, comp)
	comp, err = txt.IsComparable(pdf)
	require.NoError(t, err)
	assert.False(t, comp)
}

// TEST0582: Equivalent implies comparable but not vice versa
func Test0582_EquivalentImpliesComparable(t *testing.T) {
	a, _ := NewTaggedUrnFromString("cap:test;ext=pdf")
	b, _ := NewTaggedUrnFromString("cap:test;ext=pdf")
	equiv, err := a.IsEquivalent(b)
	require.NoError(t, err)
	assert.True(t, equiv)
	comp, err := a.IsComparable(b)
	require.NoError(t, err)
	assert.True(t, comp)

	// comparable but NOT equivalent
	general, _ := NewTaggedUrnFromString("cap:test")
	specific, _ := NewTaggedUrnFromString("cap:test;ext=pdf")
	equiv, err = general.IsEquivalent(specific)
	require.NoError(t, err)
	assert.False(t, equiv)
	comp, err = general.IsComparable(specific)
	require.NoError(t, err)
	assert.True(t, comp)
}

// TEST0583: Prefix mismatch returns error for both relations
func Test0583_PrefixMismatchErrors(t *testing.T) {
	cap, _ := NewTaggedUrnFromString("cap:test")
	media, _ := NewTaggedUrnFromString("media:")
	_, err := cap.IsEquivalent(media)
	assert.Error(t, err)
	_, err = cap.IsComparable(media)
	assert.Error(t, err)
}

// TEST0584: Empty tag set is comparable to everything with same prefix
func Test0584_EmptyTagsComparableToAll(t *testing.T) {
	empty, _ := NewTaggedUrnFromString("media:")
	specific, _ := NewTaggedUrnFromString("media:pdf;thumbnail")
	comp, err := empty.IsComparable(specific)
	require.NoError(t, err)
	assert.True(t, comp)
	equiv, err := empty.IsEquivalent(specific)
	require.NoError(t, err)
	assert.False(t, equiv)
	empty2, _ := NewTaggedUrnFromString("media:")
	equiv, err = empty.IsEquivalent(empty2)
	require.NoError(t, err)
	assert.True(t, equiv)
}

// TEST0585: String variants of IsEquivalent and IsComparable
func Test0585_StringVariants(t *testing.T) {
	urn, _ := NewTaggedUrnFromString("media:pdf")
	equiv, err := urn.IsEquivalentStr("media:pdf")
	require.NoError(t, err)
	assert.True(t, equiv)
	equiv, err = urn.IsEquivalentStr("media:")
	require.NoError(t, err)
	assert.False(t, equiv)
	comp, err := urn.IsComparableStr("media:")
	require.NoError(t, err)
	assert.True(t, comp)
	comp, err = urn.IsComparableStr("media:enc=utf-8;txt")
	require.NoError(t, err)
	assert.False(t, comp)
}

// TEST0586: Special values (*, !, ?) with IsEquivalent and IsComparable
func Test0586_SpecialValues(t *testing.T) {
	mustHave, _ := NewTaggedUrnFromString("cap:ext")
	exact, _ := NewTaggedUrnFromString("cap:ext=pdf")
	mustNot, _ := NewTaggedUrnFromString("cap:ext=!")
	unspecified, _ := NewTaggedUrnFromString("cap:ext=?")

	// must_have (*) and exact (pdf): comparable — a pdf is some ext — and
	// NOT equivalent: equivalence is "the same tag set" (tagged-urn formal,
	// `equivalent_iff_same_forms`).
	equiv, err := mustHave.IsEquivalent(exact)
	require.NoError(t, err)
	assert.False(t, equiv)
	comp, err := mustHave.IsComparable(exact)
	require.NoError(t, err)
	assert.True(t, comp)

	comp, err = mustNot.IsComparable(exact)
	require.NoError(t, err)
	assert.False(t, comp)
	equiv, err = mustNot.IsEquivalent(exact)
	require.NoError(t, err)
	assert.False(t, equiv)

	comp, err = mustNot.IsComparable(mustHave)
	require.NoError(t, err)
	assert.False(t, comp)
	equiv, err = mustNot.IsEquivalent(mustHave)
	require.NoError(t, err)
	assert.False(t, equiv)

	// unspecified (?) accepts everything, and is equivalent only to what
	// also constrains nothing.
	equiv, err = unspecified.IsEquivalent(exact)
	require.NoError(t, err)
	assert.False(t, equiv)
	equiv, err = unspecified.IsEquivalent(mustHave)
	require.NoError(t, err)
	assert.False(t, equiv)
	equiv, err = unspecified.IsEquivalent(mustNot)
	require.NoError(t, err)
	assert.False(t, equiv)
	comp, err = unspecified.IsComparable(exact)
	require.NoError(t, err)
	assert.True(t, comp)
	empty, _ := NewTaggedUrnFromString("cap:")
	equiv, err = unspecified.IsEquivalent(empty)
	require.NoError(t, err)
	assert.True(t, equiv)
}

// =========================================================================
// BUILDER TESTS
// =========================================================================

// TEST0587: Builder fluent API for tag manipulation
func Test0587_BuilderFluentAPI(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("cap").
		Marker("generate").
		Tag("target", "thumbnail").
		Tag("format", "pdf").
		Tag("output", "binary").
		Build()
	require.NoError(t, err)

	assert.True(t, urn.HasMarkerTag("generate"))
	val, exists := urn.GetTag("target")
	assert.True(t, exists)
	assert.Equal(t, exact("thumbnail"), val)
	val, exists = urn.GetTag("format")
	assert.True(t, exists)
	assert.Equal(t, exact("pdf"), val)
	val, exists = urn.GetTag("output")
	assert.True(t, exists)
	assert.Equal(t, exact("binary"), val)
}

// TEST0588: Builder with custom tags
func Test0588_BuilderCustomTags(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("cap").
		Tag("engine", "v2").
		Tag("quality", "high").
		Tag("op", "compress").
		Build()
	require.NoError(t, err)

	val, _ := urn.GetTag("engine")
	assert.Equal(t, exact("v2"), val)
	val, _ = urn.GetTag("quality")
	assert.Equal(t, exact("high"), val)
	val, _ = urn.GetTag("op")
	assert.Equal(t, exact("compress"), val)
}

// TEST0589: Builder tag overrides
func Test0589_BuilderTagOverrides(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("cap").
		Tag("op", "convert").
		Tag("format", "jpg").
		Build()
	require.NoError(t, err)

	val, _ := urn.GetTag("op")
	assert.Equal(t, exact("convert"), val)
	val, _ = urn.GetTag("format")
	assert.Equal(t, exact("jpg"), val)
}

// TEST0590: Builder empty build returns error
func Test0590_BuilderEmptyBuild(t *testing.T) {
	_, err := NewTaggedUrnBuilder("cap").Build()
	assert.Error(t, err)
}

// TEST0591: Builder with single tag
func Test0591_BuilderSingleTag(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("cap").Tag("type", "utility").Build()
	require.NoError(t, err)

	assert.Equal(t, "cap:type=utility", urn.ToString())
	val, _ := urn.GetTag("type")
	assert.Equal(t, exact("utility"), val)
	// Six-form ladder: exact value = 4 points.
	assert.Equal(t, 4, urn.Specificity())
}

// TEST0592: Builder with complex multi-tag URN
func Test0592_BuilderComplex(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("cap").
		Tag("type", "media").
		Marker("transcode").
		Tag("target", "video").
		Tag("format", "mp4").
		Tag("codec", "h264").
		Tag("quality", "1080p").
		Tag("framerate", "30fps").
		Tag("output", "binary").
		Build()
	require.NoError(t, err)

	assert.Equal(t, exact("media"), urn.AllTags()["type"])
	assert.True(t, urn.HasMarkerTag("transcode"))
	assert.Equal(t, exact("video"), urn.AllTags()["target"])
	assert.Equal(t, exact("mp4"), urn.AllTags()["format"])
	assert.Equal(t, exact("h264"), urn.AllTags()["codec"])
	assert.Equal(t, exact("1080p"), urn.AllTags()["quality"])
	assert.Equal(t, exact("30fps"), urn.AllTags()["framerate"])
	assert.Equal(t, exact("binary"), urn.AllTags()["output"])
	// Six-form ladder: 7 exact tags × 4 + 1 marker × 2 = 28 + 2 = 30.
	assert.Equal(t, 30, urn.Specificity())
}

// TEST0593: Builder with wildcards
func Test0593_BuilderWildcards(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("cap").
		Marker("convert").
		Marker("ext").
		Marker("quality").
		Build()
	require.NoError(t, err)

	assert.Equal(t, "cap:convert;ext;quality", urn.ToString())
	// Six-form ladder: 3 markers × 2 = 6.
	assert.Equal(t, 6, urn.Specificity())
	val, _ := urn.GetTag("ext")
	assert.Equal(t, Present(), val)
	val, _ = urn.GetTag("quality")
	assert.Equal(t, Present(), val)
}

// TEST0594: Builder with custom prefix
func Test0594_BuilderCustomPrefix(t *testing.T) {
	urn, err := NewTaggedUrnBuilder("myapp").Tag("key", "value").Build()
	require.NoError(t, err)

	assert.Equal(t, "myapp", urn.GetPrefix())
	assert.Equal(t, "myapp:key=value", urn.ToString())
}

// TEST0595: Builder matching with built URN
func Test0595_BuilderMatchingWithBuiltUrn(t *testing.T) {
	specificInstance, _ := NewTaggedUrnBuilder("cap").
		Tag("op", "generate").
		Tag("target", "thumbnail").
		Tag("format", "pdf").
		Build()

	generalPattern, _ := NewTaggedUrnBuilder("cap").Tag("op", "generate").Build()

	wildcardPattern, _ := NewTaggedUrnBuilder("cap").
		Tag("op", "generate").
		Tag("target", "thumbnail").
		Marker("ext").
		Build()

	conforms, err := specificInstance.ConformsTo(generalPattern)
	require.NoError(t, err)
	assert.True(t, conforms)

	conforms, err = specificInstance.ConformsTo(wildcardPattern)
	require.NoError(t, err)
	assert.False(t, conforms)

	moreSpec, err := specificInstance.IsMoreSpecificThan(generalPattern)
	require.NoError(t, err)
	assert.True(t, moreSpec)

	// Six-form ladder: exact = 4, marker (=*) = 2.
	assert.Equal(t, 12, specificInstance.Specificity()) // 3 exact × 4 = 12
	assert.Equal(t, 4, generalPattern.Specificity())    // 1 exact × 4 = 4
	assert.Equal(t, 10, wildcardPattern.Specificity())  // 2 exact × 4 + 1 * × 2 = 10
}

// TEST: Builder rejects empty value
func Test0541_BuilderRejectsEmptyValue(t *testing.T) {
	_, err := NewTaggedUrnBuilder("cap").Tag("key", "").Build()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty value")
}

// TEST0392: the bound of several URNs: the values they share, a key every one sets to differing values as the set of those values, the coarser of two comparable URNs, nothing for none, and another prefix refused
func Test0392_LeastUpperBound(t *testing.T) {
	p := func(s string) *TaggedUrn {
		u, err := NewTaggedUrnFromString(s)
		require.NoError(t, err)
		return u
	}
	bound := func(urns ...*TaggedUrn) string {
		b, err := LeastUpperBound("media", urns)
		require.NoError(t, err)
		return b.ToString()
	}

	assert.Equal(t, p("media:ext=jpeg|png;image").ToString(), bound(p("media:ext=png;image"), p("media:ext=jpeg;image")))
	// One input already holds the other: the bound is that input, not the wider `ext`.
	assert.Equal(t, p("media:ext!=pdf").ToString(), bound(p("media:ext=png"), p("media:ext!=pdf")))
	// A key one input omits says nothing there, so the bound says nothing either.
	assert.Equal(t, p("media:image").ToString(), bound(p("media:ext=png;image"), p("media:image")))
	assert.Equal(t, "media:", bound())

	_, err := LeastUpperBound("media", []*TaggedUrn{p("media:image"), p("cap:image")})
	require.Error(t, err)
	capError, ok := err.(*TaggedUrnError)
	require.True(t, ok)
	assert.Equal(t, ErrorPrefixMismatch, capError.Code)
}

func mustParse(t *testing.T, s string) *TaggedUrn {
	t.Helper()
	urn, err := NewTaggedUrnFromString(s)
	require.NoError(t, err, s)
	return urn
}

func errorCode(t *testing.T, err error) int {
	t.Helper()
	urnError, ok := err.(*TaggedUrnError)
	require.True(t, ok, "expected a TaggedUrnError, got %v", err)
	return urnError.Code
}

// TEST6752: An unquoted value that begins with ? or ! is that qualifier (x=?v is x?=v, x=!v is x!=v); a quoted one is literal
func Test6752_QualifierValueAlias(t *testing.T) {
	assert.True(t, mustParse(t, "t:x=?v").Equals(mustParse(t, "t:x?=v")))
	assert.Equal(t, "t:x?=v", mustParse(t, "t:x=?v").ToString())
	assert.Equal(t, OptionalNot("v"), mustParse(t, "t:x=?v").Constraint("x"))
	assert.True(t, mustParse(t, "t:x=!v").Equals(mustParse(t, "t:x!=v")))
	assert.Equal(t, "t:x!=v", mustParse(t, "t:x=!v").ToString())
	assert.Equal(t, PresentNot("v"), mustParse(t, "t:x=!v").Constraint("x"))

	for _, refused := range []string{"t:x=?*", "t:x=!?", "t:x=??", "t:x=?!", "t:x=!*", "t:?x=?v", "t:x!=!v"} {
		_, err := NewTaggedUrnFromString(refused)
		assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err), refused)
	}

	assert.Equal(t, "t:?x", mustParse(t, "t:x=?").ToString())
	assert.Equal(t, "t:!x", mustParse(t, "t:x=!").ToString())

	literal := mustParse(t, `t:x="?v"`)
	assert.Equal(t, exact("?v"), literal.Constraint("x"))
	assert.Equal(t, `t:x="?v"`, literal.ToString())
	assert.True(t, mustParse(t, literal.ToString()).Equals(literal))
	assert.False(t, literal.Equals(mustParse(t, "t:x?=v")))
}

// TEST6753: The prefix and every key are identifiers (an ASCII letter, then ASCII letters, digits and -), lowered, in parsing and in every constructor
func Test6753_PrefixAndKeyAreIdentifiers(t *testing.T) {
	for _, refused := range []string{
		"t:a_b=1", "t:a.b=1", "t:a/b=1", "t:a:b=1", "t:1a=1", "t:é=1", "my_app:x", "1t:x", "é:x",
	} {
		_, err := NewTaggedUrnFromString(refused)
		assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err), refused)
	}

	urn := mustParse(t, "T:A-b1=v")
	assert.Equal(t, "t", urn.GetPrefix())
	assert.Equal(t, exact("v"), urn.Constraint("a-b1"))

	_, err := NewTaggedUrnFromTags("t", map[string]Constraint{"a_b": exact("v")})
	assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err))
	_, err = Empty("my_app")
	assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err))
	_, err = NewTaggedUrnBuilder("1t").Tag("x", "v").Build()
	assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err))
	_, err = NewTaggedUrnBuilder("t").Tag("a.b", "v").Build()
	assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err))
	empty, err := Empty("t")
	require.NoError(t, err)
	_, err = empty.WithTag("a/b", exact("v"))
	assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err))
	_, err = LeastUpperBound("a:b", nil)
	assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err))

	built, err := NewTaggedUrnBuilder("T").Tag("Key-2", "v").Build()
	require.NoError(t, err)
	assert.True(t, built.Equals(mustParse(t, "t:key-2=v")))
}

// quotedLiteral is value written as a quoted literal: `"`, with `"` and `\` escaped.
func quotedLiteral(value string) string {
	var b strings.Builder
	b.WriteRune('"')
	for _, c := range value {
		if c == '"' || c == '\\' {
			b.WriteRune('\\')
		}
		b.WriteRune(c)
	}
	b.WriteRune('"')
	return b.String()
}

// TEST6754: Every value a URN holds prints so that it reads back as itself
func Test6754_EveryValueReadsBack(t *testing.T) {
	for _, value := range []string{
		"a,b", "a(b)", "x@y#z", "a\tb", "Été", "a b", "a;b", "a=b", "q\"q", "b\\s", "plain", "?v",
		"!v", "*", "?", "!", "*v",
	} {
		urn := mustParse(t, "t:k="+quotedLiteral(value))
		assert.Equal(t, exact(value), urn.Constraint("k"), "stored value of %q", value)
		printed := urn.ToString()
		reparsed, err := NewTaggedUrnFromString(printed)
		require.NoError(t, err, "%q printed as %s does not read back", value, printed)
		assert.True(t, reparsed.Equals(urn), "%q printed as %s", value, printed)
		assert.Equal(t, exact(value), reparsed.Constraint("k"))
	}
}

// TEST6755: An unquoted value takes any character but ; = | " \ and whitespace
func Test6755_UnquotedValueTakesAnyNonSeparator(t *testing.T) {
	urn := mustParse(t, "t:k=a,b(c)")
	assert.Equal(t, exact("a,b(c)"), urn.Constraint("k"))

	symbols := mustParse(t, "t:k=x@y#z+%&~'[]{}<>^$")
	assert.Equal(t, exact("x@y#z+%&~'[]{}<>^$"), symbols.Constraint("k"))
	// `|` separates the values of a set.
	assert.Equal(t, OneOf([]string{"a", "b"}, false), mustParse(t, "t:k=a|b").Constraint("k"))

	assert.Equal(t, exact("a,b"), mustParse(t, "t:k=A,B").Constraint("k"))

	_, err := NewTaggedUrnFromString("t:k=a\tb")
	assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err))

	for _, u := range []*TaggedUrn{urn, symbols} {
		assert.True(t, mustParse(t, u.ToString()).Equals(u))
	}
}

// TEST7427: An unquoted value is lowered by Unicode case mapping, every letter with a lowercase form, and a value lowering would change prints quoted
func Test7427_UnquotedValueLoweredByUnicode(t *testing.T) {
	assert.Equal(t, exact("été"), mustParse(t, "t:k=ÉTÉ").Constraint("k"))
	// Final_Sigma: a capital sigma ending a word lowers to `ς`.
	assert.Equal(t, exact("σας"), mustParse(t, "t:k=ΣΑΣ").Constraint("k"))
	assert.Equal(t, exact("i̇"), mustParse(t, "t:k=İ").Constraint("k"))

	quoted := mustParse(t, `t:k="ÉTÉ"`)
	assert.Equal(t, exact("ÉTÉ"), quoted.Constraint("k"))
	assert.Equal(t, `t:k="ÉTÉ"`, quoted.ToString())

	assert.True(t, mustParse(t, "t:k=été").Equals(mustParse(t, `t:k="été"`)))

	// A titlecase letter is changed by lowering, so it is quoted.
	titlecase := mustParse(t, `t:k="ǅ"`)
	assert.Equal(t, exact("ǅ"), titlecase.Constraint("k"))
	assert.Equal(t, `t:k="ǅ"`, titlecase.ToString())

	for _, u := range []*TaggedUrn{
		mustParse(t, "t:k=ÉTÉ"), mustParse(t, "t:k=ΣΑΣ"), mustParse(t, "t:k=İ"), quoted, titlecase,
	} {
		assert.True(t, mustParse(t, u.ToString()).Equals(u))
	}
}

// TEST6756: A quoted value is the literal value: a quoted *, ? or ! is never a sigil, and a quoted ?=v is never a qualifier
func Test6756_QuotedValueIsLiteral(t *testing.T) {
	star := mustParse(t, `t:x="*"`)
	assert.Equal(t, exact("*"), star.Constraint("x"))
	assert.False(t, star.Equals(mustParse(t, "t:x")))
	assert.Equal(t, `t:x="*"`, star.ToString())
	assert.True(t, mustParse(t, star.ToString()).Equals(star))
	conforms, err := star.ConformsTo(mustParse(t, "t:x"))
	require.NoError(t, err)
	assert.True(t, conforms)
	conforms, err = mustParse(t, "t:x").ConformsTo(star)
	require.NoError(t, err)
	assert.False(t, conforms)

	question := mustParse(t, `t:x="?"`)
	assert.Equal(t, exact("?"), question.Constraint("x"))
	equivalent, err := question.IsEquivalent(mustParse(t, "t:?x"))
	require.NoError(t, err)
	assert.False(t, equivalent)

	assert.Equal(t, exact("!"), mustParse(t, `t:x="!"`).Constraint("x"))
	assert.Equal(t, exact("?=v"), mustParse(t, `t:x="?=v"`).Constraint("x"))

	optional := mustParse(t, `t:?x="*"`)
	assert.Equal(t, OptionalNot("*"), optional.Constraint("x"))
	assert.Equal(t, `t:x?="*"`, optional.ToString())
	assert.True(t, mustParse(t, optional.ToString()).Equals(optional))

	// The builder's exact value is literal too
	built, err := NewTaggedUrnBuilder("t").Tag("x", "*").Build()
	require.NoError(t, err)
	assert.True(t, built.Equals(star))
}

// TEST7241: URNs are ordered by their parts, never their text: the prefix, then each tag in key order by key, then by its constraint's form (unconstrained, optionalNot, present, presentNot, exact, absent), then by its value
func Test7241_UrnsAreOrderedByTheirParts(t *testing.T) {
	before := func(a, b string) {
		assert.Equal(t, -1, mustParse(t, a).Compare(mustParse(t, b)), "%s stands before %s", a, b)
		assert.Equal(t, 1, mustParse(t, b).Compare(mustParse(t, a)), "%s stands after %s", b, a)
	}

	// The text orders file-path first; the parts order file first.
	assert.Less(t, mustParse(t, "t:file-path").ToString(), mustParse(t, "t:file;sample").ToString())
	before("t:file;sample", "t:file-path")
	// The prefix decides first.
	before("b:z", "c:a")
	// A URN whose tags are the beginning of another's stands first.
	before("t:file", "t:file;sample")
	// One key, each form in the truth table's order.
	forms := []string{"t:?x", "t:x?=v", "t:x", "t:x!=v", "t:x=v", "t:!x"}
	for i := 0; i+1 < len(forms); i++ {
		before(forms[i], forms[i+1])
	}
	// One form, values in their own order; a quoted value is a value.
	before("t:x=ascii", "t:x=utf8")
	before(`t:x="*"`, "t:x=a")
	before("t:x?=a", "t:x?=b")
	// Writing order is no part of it.
	assert.Equal(t, 0, mustParse(t, "t:b;a").Compare(mustParse(t, "t:a;b")))
}

// TEST7223: A URN read back from its model handle is the URN: its prefix and every
// tag, each form and a quoted value included.
func Test7223_UrnReadBackFromItsHandle(t *testing.T) {
	for _, text := range []string{`media:!a;?b;c?=v;d;e=v;f!=v;g="x y"`, "cap:", "media:pdf"} {
		urn := mustParse(t, text)
		back, err := NewTaggedUrnFromFormal(urn.Formal())
		require.NoError(t, err, text)
		assert.Equal(t, urn.GetPrefix(), back.GetPrefix(), text)
		assert.Equal(t, urn.AllTags(), back.AllTags(), text)
		assert.True(t, back.Equals(urn), text)
	}
}

// TEST7224: Each set form parses to the set it writes and prints canonically — values once,
// in increasing order, `!` last — reading back as itself; the qualifier aliases write the same sets.
func Test7224_SetFormsParseAndPrint(t *testing.T) {
	for _, tc := range []struct {
		text       string
		constraint Constraint
		printed    string
	}{
		{"t:x=b|a", OneOf([]string{"a", "b"}, false), "t:x=a|b"},
		{"t:x!=b|a", NoneOf([]string{"a", "b"}, false), "t:x!=a|b"},
		{"t:x?=b|a", NoneOf([]string{"a", "b"}, true), "t:x?=a|b"},
		{"t:x=b|!|a", OneOf([]string{"a", "b"}, true), "t:x=a|b|!"},
		{"t:x=a|!", OneOf([]string{"a"}, true), "t:x=a|!"},
		{`t:x="a|b"|c`, OneOf([]string{"a|b", "c"}, false), `t:x="a|b"|c`},
		{"t:!x=a|b", NoneOf([]string{"a", "b"}, false), "t:x!=a|b"},
		{"t:?x=a|b", NoneOf([]string{"a", "b"}, true), "t:x?=a|b"},
	} {
		urn := mustParse(t, tc.text)
		assert.Equal(t, tc.constraint, urn.Constraint("x"), tc.text)
		assert.Equal(t, tc.printed, urn.ToString(), tc.text)
		assert.True(t, mustParse(t, tc.printed).Equals(urn), tc.printed)
	}
	// One value is the single form it always was.
	assert.Equal(t, Exact("a"), mustParse(t, "t:x=a").Constraint("x"))
}

// TEST7225: A set of values refuses a value given twice, an empty member, a bare sigil or
// qualifier among its values, and `!` under a qualifier; a literal `|` is quoted.
func Test7225_SetFormsRefused(t *testing.T) {
	for _, text := range []string{"t:x=a|a", "t:x=a|!|!", "t:x!=a|a"} {
		_, err := NewTaggedUrnFromString(text)
		assert.Equal(t, ErrorDuplicateValue, errorCode(t, err), text)
	}
	for _, text := range []string{"t:x=a|*", "t:x=a|?", "t:x=?a|b", "t:x=a|!b", "t:x!=a|!", "t:x?=a|!"} {
		_, err := NewTaggedUrnFromString(text)
		assert.Equal(t, ErrorInvalidCharacter, errorCode(t, err), text)
	}
	for _, text := range []string{"t:x=a|", "t:x=a||b", "t:x=|a", "t:x=!|!"} {
		_, err := NewTaggedUrnFromString(text)
		assert.Error(t, err, text)
	}
	quoted := mustParse(t, `t:x="a|b"`)
	assert.Equal(t, Exact("a|b"), quoted.Constraint("x"))
	assert.Equal(t, `t:x="a|b"`, quoted.ToString())
}

// TEST7226: The bound of several URNs is exact per key: png and jpeg are bound by
// ext=jpeg|png, a value and its absence by ext=v|!, and a value and any value by ext.
func Test7226_BoundIsExactPerKey(t *testing.T) {
	bound := func(texts ...string) string {
		urns := make([]*TaggedUrn, 0, len(texts))
		for _, text := range texts {
			urns = append(urns, mustParse(t, text))
		}
		b, err := LeastUpperBound("media", urns)
		require.NoError(t, err)
		return b.ToString()
	}
	assert.Equal(t, "media:ext=jpeg|png", bound("media:ext=png", "media:ext=jpeg"))
	assert.Equal(t, "media:ext=png|!", bound("media:ext=png", "media:!ext"))
	assert.Equal(t, "media:ext", bound("media:ext=png", "media:ext"))
	assert.Equal(t, "media:ext=a|b|c", bound("media:ext=a|b", "media:ext=b|c"))
	assert.Equal(t, "media:ext", bound("media:ext!=a", "media:ext=a"))
}

// TEST7227: A set scores by what it allows — two or more values 3, absence and some
// values 1 — and narrowing never lowers a score, though two on one chain can tie.
func Test7227_SetScores(t *testing.T) {
	score := func(text string) int { return mustParse(t, text).Specificity() }
	assert.Equal(t, 3, score("t:x=a|b"))
	assert.Equal(t, 3, score("t:x!=a|b"))
	assert.Equal(t, 1, score("t:x?=a|b"))
	assert.Equal(t, 1, score("t:x=a|!"))
	assert.Equal(t, 3, score("t:x=a|b|c"))
	assert.GreaterOrEqual(t, score("t:x=a|b"), score("t:x"))
	mn, e, pnv, mha, anv := mustParse(t, "t:x=a|b;y=a|!;z").SpecificityTuple()
	assert.Equal(t, [5]int{0, 0, 1, 1, 1}, [5]int{mn, e, pnv, mha, anv})
}

// TEST7210: A written tag lets its key be absent exactly when it is !k, ?k or k?=v;
// a key the URN does not mention says nothing of it, so it allows absence too.
func Test7210_AdmitsAbsenceByForm(t *testing.T) {
	urn, err := NewTaggedUrnFromString("media:!a;?b;c?=v;d;e=v;f!=v")
	require.NoError(t, err)
	assert.True(t, urn.AdmitsAbsence("a"))
	assert.True(t, urn.AdmitsAbsence("b"))
	assert.True(t, urn.AdmitsAbsence("c"))
	assert.False(t, urn.AdmitsAbsence("d"))
	assert.False(t, urn.AdmitsAbsence("e"))
	assert.False(t, urn.AdmitsAbsence("f"))
	assert.True(t, urn.AdmitsAbsence("g"))
	// Keys are read as the URN stores them: lowercase.
	assert.True(t, urn.AdmitsAbsence("A"))
}
