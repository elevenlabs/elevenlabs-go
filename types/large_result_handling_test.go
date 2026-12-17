package types

import (
	"testing"
)

func TestLargeResultHandlingRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "enabled": true,
  "max_text_result_length": 123,
  "max_voice_result_length": 123
}`
	assertRoundTrip(t, wire, new(LargeResultHandling))
}

func TestLargeResultHandlingRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "enabled": true,
  "max_text_result_length": 123,
  "max_voice_result_length": 123
}`
	assertRoundTrip(t, wire, new(LargeResultHandling))
}

func TestLargeResultHandlingRoundTrip3(t *testing.T) {
	t.Parallel()
	const wire = `{
  "enabled": true,
  "max_text_result_length": 123,
  "max_voice_result_length": 123
}`
	assertRoundTrip(t, wire, new(LargeResultHandling))
}

func TestLargeResultHandlingRoundTrip4(t *testing.T) {
	t.Parallel()
	const wire = `{
  "enabled": true,
  "max_text_result_length": 123,
  "max_voice_result_length": 123
}`
	assertRoundTrip(t, wire, new(LargeResultHandling))
}
