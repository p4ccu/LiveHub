// Package webassets embeds the brand logo served by the router so the Docker
// image and web endpoints carry the same asset without extra runtime files.
package webassets

import _ "embed"

// LogoSVG is the vector LiveHub brand mark.
//
//go:embed assets/logo.svg
var LogoSVG []byte

// LogoPNG is the 512×512 PNG brand mark used by web pages and icon consumers.
//
//go:embed assets/logo.png
var LogoPNG []byte

// FaviconICO is the multi-resolution favicon.
//
//go:embed assets/favicon.ico
var FaviconICO []byte
