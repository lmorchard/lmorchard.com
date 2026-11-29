// Package design holds the shared outpost design language: the token set, the
// prose elements, and the visual components that every lmorchard.com site
// renders. It exists so that six sites cannot quietly drift apart.
//
// The files here are the single source of truth. Every site consumes them at
// build time and flattens them into the page; none of them are fetched over the
// network at runtime. That is deliberate:
//
//   - No second request. Inlining a sheet this size (17.6 KB raw, 3.2 KB
//     gzipped) costs essentially nothing next to a render-blocking fetch.
//   - No cross-origin problem. Theme handling on the consuming sites reads
//     document.styleSheets to retint; a cross-origin sheet throws SecurityError
//     and is skipped SILENTLY, which would leave half-themed pages that vary by
//     platform.
//   - No @import. An @import'ed sheet is a separate CSSStyleSheet object that
//     the same theme machinery never reaches.
//
// The values are typed template.CSS / template.JS rather than string because
// html/template escapes contextually: a plain string injected inside <style> is
// run through the CSS escaper and mangled, and likewise inside <script>. These
// types mark the content as trusted. That is safe only because the content is
// developer-authored at build time and never contains user data. Do not feed
// these accessors anything derived from input.
package design

import (
	_ "embed"
	"html/template"
	"strings"
)

// OutpostCSS is the shared stylesheet: custom properties, prose elements, and
// the visual components (sheet, section header, cards, entries).
//
// Layer order in this file is significant -- tokens, then elements, then
// components. Sites supply values for the tokens; this file supplies only names
// and structure. Nothing here may depend on a site's layout.
//
//go:embed outpost.css
var outpostCSS string

// mazeJS is the 10 PRINT background generator. It builds a 64x64-cell SVG tile
// at 24px cells as a data URI and hands it to CSS as a repeating
// background-image, so the browser scrolls the layer itself and there is no
// per-frame cost. It has no dependencies.
//
// It reads --pattern-ink from the document to choose the stroke colour, so it
// must run after the stylesheet is in the document.
//
//go:embed maze.js
var mazeJS string

// CSS returns the shared stylesheet for inlining into a page's <style> element.
//
// The trailing newline is trimmed so callers control their own output
// formatting: a <style> block wants the closing tag on its own line, and an
// embedded string that ends in a newline would put the tag hard against the last
// rule. Keeping that decision at the call site is what lets an extracted
// stylesheet be byte-identical to the inline block it replaced, which is the
// check that this extraction changed no styling.
func CSS() template.CSS { return template.CSS(strings.TrimRight(outpostCSS, "\n")) }

// MazeJS returns the background generator for inlining into a page's
// <script type="module"> element. Trailing newline trimmed for the same reason
// as CSS.
func MazeJS() template.JS { return template.JS(strings.TrimRight(mazeJS, "\n")) }
