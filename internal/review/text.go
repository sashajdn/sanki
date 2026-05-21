// Package review contains the helpers the `sanki review` subcommands need:
// HTML cleaning, audio extraction, local interval previews, and shelling
// out to the OS audio player. Everything here is intentionally pure (no
// network/IO) except PlayAudio, so the loop can be unit-tested cheaply.
package review

import (
	"html"
	"regexp"
	"strings"
)

// soundTagPattern matches Anki's `[sound:filename.ext]` audio marker.
var soundTagPattern = regexp.MustCompile(`\[sound:([^\]]+)\]`)

// htmlTagPattern matches a single HTML tag. Anki fields are HTML, so we
// need to strip them for a clean terminal display. A regex is good enough
// here — Anki's HTML is well-formed (Qt-generated) and we don't need to
// preserve structure, only text.
var htmlTagPattern = regexp.MustCompile(`<[^>]+>`)

// styleOrScriptBlockPattern matches a `<style>...</style>` or
// `<script>...</script>` block including its contents. Anki's rendered
// question/answer HTML typically prefixes the card's CSS via a `<style>`
// tag; without removing the contents we'd leak `.card { font-family: ... }`
// into the displayed front text.
var styleOrScriptBlockPattern = regexp.MustCompile(`(?is)<(style|script)[^>]*>.*?</\s*(style|script)\s*>`)

// whitespaceCollapsePattern collapses runs of whitespace down to one space,
// since stripped HTML often leaves stray blank lines and double-spaces.
var whitespaceCollapsePattern = regexp.MustCompile(`[ \t]+`)

// blankLineCollapsePattern collapses 3+ newlines down to a paragraph break.
var blankLineCollapsePattern = regexp.MustCompile(`\n{3,}`)

// ExtractAudio returns the filenames referenced by `[sound:...]` markers,
// in order of first appearance, with duplicates removed.
func ExtractAudio(fieldHTML string) []string {
	matchedSoundTags := soundTagPattern.FindAllStringSubmatch(fieldHTML, -1)
	if len(matchedSoundTags) == 0 {
		return nil
	}

	seenFilenames := make(map[string]struct{}, len(matchedSoundTags))
	orderedFilenames := make([]string, 0, len(matchedSoundTags))
	for _, singleMatch := range matchedSoundTags {
		extractedFilename := strings.TrimSpace(singleMatch[1])
		if extractedFilename == "" {
			continue
		}
		if _, alreadySeen := seenFilenames[extractedFilename]; alreadySeen {
			continue
		}
		seenFilenames[extractedFilename] = struct{}{}
		orderedFilenames = append(orderedFilenames, extractedFilename)
	}
	return orderedFilenames
}

// StripHTML turns Anki's HTML field content into clean terminal text:
//   - `<br>`, `<br/>`, `<div>`, `<p>` become newlines
//   - `[sound:...]` markers are removed (call ExtractAudio first to keep them)
//   - all other tags are dropped
//   - HTML entities are decoded
//   - whitespace is collapsed
func StripHTML(fieldHTML string) string {
	if fieldHTML == "" {
		return ""
	}

	intermediateText := fieldHTML

	// Drop <style>/<script> blocks before anything else — their contents
	// (CSS, JS) would otherwise survive plain tag-stripping as raw text.
	intermediateText = styleOrScriptBlockPattern.ReplaceAllString(intermediateText, "")

	// Convert structural tags to newlines before stripping the rest, so we
	// preserve line breaks the user saw in Anki.
	for _, blockTagPattern := range []string{
		`(?i)<br\s*/?>`,
		`(?i)</div>`,
		`(?i)</p>`,
		`(?i)</li>`,
		`(?i)</tr>`,
	} {
		blockTagRegex := regexp.MustCompile(blockTagPattern)
		intermediateText = blockTagRegex.ReplaceAllString(intermediateText, "\n")
	}

	intermediateText = soundTagPattern.ReplaceAllString(intermediateText, "")
	intermediateText = htmlTagPattern.ReplaceAllString(intermediateText, "")
	intermediateText = html.UnescapeString(intermediateText)
	intermediateText = whitespaceCollapsePattern.ReplaceAllString(intermediateText, " ")
	intermediateText = blankLineCollapsePattern.ReplaceAllString(intermediateText, "\n\n")

	// Trim each line individually so " hello " becomes "hello" without
	// merging lines.
	cleanedLines := make([]string, 0)
	for _, singleLine := range strings.Split(intermediateText, "\n") {
		cleanedLines = append(cleanedLines, strings.TrimSpace(singleLine))
	}
	return strings.TrimSpace(strings.Join(cleanedLines, "\n"))
}
