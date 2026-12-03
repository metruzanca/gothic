// Package devclient embeds the gothic development client.
package devclient

import _ "embed"

// DevJS is the client script served at /_gothic/dev/client.js in dev mode.
//
//go:embed dev.js
var DevJS []byte
