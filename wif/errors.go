package wif

// Categories from the WIF client behavior spec; identical in every SDK.
const (
	CategoryConfigInvalid          = "config_invalid"
	CategorySourceTokenUnavailable = "source_token_unavailable"
	CategoryExchangeRejected       = "exchange_rejected"
	CategoryExchangeUnavailable    = "exchange_unavailable"
	CategoryTokenRejected          = "token_rejected"
)

// Error is a workload identity federation failure; branch on Category, never on the message.
//
// Requests return it wrapped (an *url.Error from net/http), so match it with errors.As.
type Error struct {
	Category string
	// OAuthError and OAuthErrorDescription are the exchange's error fields, on exchange_rejected only.
	OAuthError            string
	OAuthErrorDescription string

	message   string
	permanent bool
}

func (e *Error) Error() string {
	return e.message
}

func newError(category, cause string) *Error {
	return &Error{Category: category, message: "ElevenLabs WIF " + category + ": " + cause}
}

func configInvalid(cause string) *Error {
	return newError(CategoryConfigInvalid, cause)
}

func sourceUnavailable(cause string) *Error {
	return newError(CategorySourceTokenUnavailable, cause)
}

// sourceMisconfigured is a source_token_unavailable that no retry can fix, such as an unset variable or a refused URL.
func sourceMisconfigured(cause string) *Error {
	err := sourceUnavailable(cause)
	err.permanent = true
	return err
}

func exchangeUnavailable(cause string) *Error {
	return newError(CategoryExchangeUnavailable, cause)
}

func tokenRejected(cause string) *Error {
	return newError(CategoryTokenRejected, cause)
}

// isPermanent reports whether retrying the attempt that returned the error is pointless.
func (e *Error) isPermanent() bool {
	return e.Category == CategoryConfigInvalid || e.permanent
}
