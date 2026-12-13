package main

import (
	"io"
	"net/http"
)

// RoundTrip replaces the network boundary only; the production pagination,
// request headers, JSON decoding, and error handling still run normally.
type commentTestTransport func(*http.Request) (*http.Response, error)

func (transport commentTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

type commentTestBody struct {
	io.Reader
	closed bool
}

func (body *commentTestBody) Close() error {
	body.closed = true
	return nil
}
