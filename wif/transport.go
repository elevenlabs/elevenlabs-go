package wif

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

const (
	invalidWIFToken         = "invalid_wif_token"
	maxUnauthorized         = 64 * 1024
	maxWatchedFrame         = 4 * 1024
	frameOpcodeContinuation = 0x0
	frameOpcodeText         = 0x1
	frameOpcodeBinary       = 0x2
	frameFinalBit           = 0x80
	frameMaskedBit          = 0x80
	frameLengthField        = 0x7f
)

// transport sends the WIF token, never xi-api-key, and retries once with a fresh token on a 401 invalid_wif_token.
type transport struct {
	credentials *Credentials
	base        http.RoundTripper
	manager     *tokenManager // nil until ResolveAuth binds it to a client's base URL
	err         error         // a configuration error every request returns
}

func (t *transport) RoundTrip(request *http.Request) (*http.Response, error) {
	if t.err != nil {
		closeRequestBody(request)
		return nil, t.err
	}
	if t.manager == nil {
		closeRequestBody(request)
		return nil, configInvalid("a workload identity HTTP client works only through client.NewClient")
	}
	if !sameOriginAsFirstHop(request) {
		// http.Client strips Authorization on a cross-host redirect, but sends every hop through this transport:
		// adding the token here would hand it to whatever host the redirect names. The hop's own headers are
		// http.Client's to decide; the token was only ever on our clone of the first request.
		return t.base.RoundTrip(request)
	}
	// A per-call base URL bypasses the check on the client's; the token must never go out in cleartext.
	if err := requireHTTPSOrLoopback(request.URL.String(), "the request URL"); err != nil {
		closeRequestBody(request)
		return nil, err
	}
	token, err := t.manager.get(request.Context())
	if err != nil {
		closeRequestBody(request)
		return nil, err
	}
	response, err := t.base.RoundTrip(withToken(request, request.Body, token))
	if err != nil {
		return nil, err
	}
	if response.StatusCode == http.StatusSwitchingProtocols {
		t.watchAuthError(response, token)
		return response, nil
	}
	if !isInvalidWIFToken(response) {
		return response, nil
	}
	response.Body.Close()
	t.manager.invalidate(token)

	body := request.Body
	if body != nil && body != http.NoBody {
		if request.GetBody == nil {
			return nil, tokenRejected("the token expired and the request body cannot be replayed")
		}
		if body, err = request.GetBody(); err != nil {
			return nil, tokenRejected("the token expired and the request body cannot be replayed")
		}
	}
	if token, err = t.manager.get(request.Context()); err != nil {
		if body != nil {
			body.Close()
		}
		return nil, err
	}
	response, err = t.base.RoundTrip(withToken(request, body, token))
	if err != nil {
		return nil, err
	}
	if response.StatusCode == http.StatusSwitchingProtocols {
		t.watchAuthError(response, token)
		return response, nil
	}
	if isInvalidWIFToken(response) {
		response.Body.Close()
		return nil, tokenRejected("the API rejected a fresh token")
	}
	return response, nil
}

// withToken is a copy of the request carrying the token; a RoundTripper must not change the caller's request.
func withToken(request *http.Request, body io.ReadCloser, token string) *http.Request {
	out := request.Clone(request.Context())
	out.Body = body
	out.Header.Del("xi-api-key")
	out.Header.Set("Authorization", "Bearer "+token)
	return out
}

// sameOriginAsFirstHop is true for a request http.Client did not create from a redirect, and for a redirect hop
// with the scheme, host and port of the request that started the chain.
func sameOriginAsFirstHop(request *http.Request) bool {
	first := request
	for first.Response != nil && first.Response.Request != nil {
		first = first.Response.Request
	}
	return first == request || (request.URL.Scheme == first.URL.Scheme && canonicalHost(request.URL) == canonicalHost(first.URL))
}

func canonicalHost(u *url.URL) string {
	host, port := strings.ToLower(u.Hostname()), u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	return net.JoinHostPort(host, port)
}

func closeRequestBody(request *http.Request) {
	if request.Body != nil {
		request.Body.Close()
	}
}

// isInvalidWIFToken reads the body of a 401 only, and leaves all of it readable: reading others would break streams.
func isInvalidWIFToken(response *http.Response) bool {
	if response.StatusCode != http.StatusUnauthorized {
		return false
	}
	// Inspect a bounded prefix only, and hand the caller that prefix followed by whatever was not read.
	original := response.Body
	data, _ := io.ReadAll(io.LimitReader(original, maxUnauthorized))
	response.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(data), original), original}
	var body struct {
		Detail json.RawMessage `json:"detail"`
	}
	var detail struct {
		Status string `json:"status"`
	}
	return json.Unmarshal(data, &body) == nil && json.Unmarshal(body.Detail, &detail) == nil && detail.Status == invalidWIFToken
}

// watchAuthError drops the token a handshake used when the server answers it with an auth_error message: the
// realtime servers accept the handshake, send auth_error and close instead of answering 401. The next connect
// then exchanges a fresh token.
func (t *transport) watchAuthError(response *http.Response, token string) {
	if strings.Contains(strings.ToLower(response.Header.Get("Sec-WebSocket-Extensions")), "permessage-deflate") {
		return // Compressed frames cannot be read here; coder/websocket does not negotiate compression by default.
	}
	stream, ok := response.Body.(io.ReadWriteCloser)
	if !ok {
		return
	}
	response.Body = &authErrorWatcher{ReadWriteCloser: stream, onAuthError: func() { t.manager.invalidate(token) }}
}

// authErrorWatcher reads the server's frames as they pass, and calls onAuthError once for an auth_error message.
type authErrorWatcher struct {
	io.ReadWriteCloser
	onAuthError func()

	done      bool
	header    []byte
	inPayload bool
	remaining uint64
	masked    bool
	mask      [4]byte
	payload   []byte // the current frame's

	// The text message being read, which may arrive as a text frame and continuation frames with control
	// frames between them; dropped once it is over maxWatchedFrame.
	frameOpcode byte
	frameFinal  bool
	inText      bool
	tooLarge    bool
	message     []byte
}

func (w *authErrorWatcher) Read(p []byte) (int, error) {
	n, err := w.ReadWriteCloser.Read(p)
	if n > 0 && !w.done {
		w.feed(p[:n])
	}
	return n, err
}

func (w *authErrorWatcher) feed(data []byte) {
	for len(data) > 0 && !w.done {
		if !w.inPayload {
			w.header = append(w.header, data[0])
			data = data[1:]
			w.parseHeader()
			continue
		}
		n := uint64(len(data))
		if n > w.remaining {
			n = w.remaining
		}
		if w.collecting() {
			w.payload = append(w.payload, data[:n]...)
		}
		w.remaining -= n
		data = data[n:]
		if w.remaining == 0 {
			w.finishFrame()
		}
	}
}

// parseHeader starts the payload once the frame header is complete.
func (w *authErrorWatcher) parseHeader() {
	h := w.header
	if len(h) < 2 {
		return
	}
	masked := h[1]&frameMaskedBit != 0
	size := 2
	switch h[1] & frameLengthField {
	case 126:
		size += 2
	case 127:
		size += 8
	}
	if masked {
		size += 4
	}
	if len(h) < size {
		return
	}
	var length uint64
	switch code := h[1] & frameLengthField; code {
	case 126:
		length = uint64(h[2])<<8 | uint64(h[3])
	case 127:
		for _, b := range h[2:10] {
			length = length<<8 | uint64(b)
		}
	default:
		length = uint64(code)
	}
	w.masked = masked
	if masked {
		copy(w.mask[:], h[size-4:size])
	}
	w.frameOpcode = h[0] & 0x0f
	w.frameFinal = h[0]&frameFinalBit != 0
	switch w.frameOpcode {
	case frameOpcodeText:
		w.inText, w.tooLarge, w.message = true, false, w.message[:0]
	case frameOpcodeBinary:
		w.inText = false
	}
	if w.collecting() && uint64(len(w.message))+length > maxWatchedFrame {
		w.tooLarge = true
	}
	w.remaining = length
	w.payload = w.payload[:0]
	w.inPayload = true
	if length == 0 {
		w.finishFrame()
	}
}

// collecting is true while the current frame belongs to a text message small enough to read.
func (w *authErrorWatcher) collecting() bool {
	isData := w.frameOpcode == frameOpcodeText || w.frameOpcode == frameOpcodeContinuation
	return isData && w.inText && !w.tooLarge
}

func (w *authErrorWatcher) finishFrame() {
	if w.collecting() {
		if w.masked {
			for i := range w.payload {
				w.payload[i] ^= w.mask[i%4]
			}
		}
		w.message = append(w.message, w.payload...)
	}
	isData := w.frameOpcode == frameOpcodeText || w.frameOpcode == frameOpcodeContinuation || w.frameOpcode == frameOpcodeBinary
	if isData && w.frameFinal {
		if w.inText && !w.tooLarge {
			var message struct {
				MessageType string `json:"message_type"`
			}
			if json.Unmarshal(w.message, &message) == nil && message.MessageType == "auth_error" {
				w.done = true
				w.onAuthError()
			}
		}
		w.inText, w.tooLarge, w.message = false, false, w.message[:0]
	}
	w.header = w.header[:0]
	w.inPayload = false
}
