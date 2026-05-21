package review

import (
	"reflect"
	"testing"
)

func TestExtractAudio_PullsFilenamesInOrder(t *testing.T) {
	inputFieldHTML := `Word: <b>cat</b>[sound:word.mp3]<br>Sentence: <i>I like cats.</i>[sound:sentence.mp3]`

	extractedFilenames := ExtractAudio(inputFieldHTML)

	expectedFilenames := []string{"word.mp3", "sentence.mp3"}
	if !reflect.DeepEqual(extractedFilenames, expectedFilenames) {
		t.Errorf("got %v, want %v", extractedFilenames, expectedFilenames)
	}
}

func TestExtractAudio_DeduplicatesRepeatedFiles(t *testing.T) {
	inputFieldHTML := `[sound:a.mp3] some text [sound:a.mp3] [sound:b.mp3] [sound:a.mp3]`

	extractedFilenames := ExtractAudio(inputFieldHTML)

	expectedFilenames := []string{"a.mp3", "b.mp3"}
	if !reflect.DeepEqual(extractedFilenames, expectedFilenames) {
		t.Errorf("got %v, want %v", extractedFilenames, expectedFilenames)
	}
}

func TestExtractAudio_ReturnsNilWhenNoSoundTags(t *testing.T) {
	extractedFilenames := ExtractAudio("Plain text with no audio")
	if extractedFilenames != nil {
		t.Errorf("expected nil, got %v", extractedFilenames)
	}
}

func TestStripHTML_RemovesTagsAndPreservesLineBreaks(t *testing.T) {
	inputFieldHTML := `<div>Line one</div><div>Line two</div>Line three`

	cleanedText := StripHTML(inputFieldHTML)

	expectedText := "Line one\nLine two\nLine three"
	if cleanedText != expectedText {
		t.Errorf("got %q, want %q", cleanedText, expectedText)
	}
}

func TestStripHTML_DivAndBrProduceBlankLine(t *testing.T) {
	// `</div><br>` is two block breaks in Anki HTML and renders as a blank line.
	inputFieldHTML := `<div>Line one</div><br>Line two`

	cleanedText := StripHTML(inputFieldHTML)

	expectedText := "Line one\n\nLine two"
	if cleanedText != expectedText {
		t.Errorf("got %q, want %q", cleanedText, expectedText)
	}
}

func TestStripHTML_RemovesSoundTags(t *testing.T) {
	inputFieldHTML := `Hello [sound:foo.mp3] world`

	cleanedText := StripHTML(inputFieldHTML)

	expectedText := "Hello  world"
	// The double-space is collapsed to single by the whitespace collapser:
	expectedText = "Hello world"
	if cleanedText != expectedText {
		t.Errorf("got %q, want %q", cleanedText, expectedText)
	}
}

func TestStripHTML_DecodesEntities(t *testing.T) {
	inputFieldHTML := `Don&#39;t &amp; can&#39;t`

	cleanedText := StripHTML(inputFieldHTML)

	expectedText := "Don't & can't"
	if cleanedText != expectedText {
		t.Errorf("got %q, want %q", cleanedText, expectedText)
	}
}

func TestStripHTML_CollapsesExcessNewlines(t *testing.T) {
	inputFieldHTML := `<div>A</div><div></div><div></div><div></div><div>B</div>`

	cleanedText := StripHTML(inputFieldHTML)

	// Three or more blank lines collapse to a single blank line (paragraph break).
	expectedText := "A\n\nB"
	if cleanedText != expectedText {
		t.Errorf("got %q, want %q", cleanedText, expectedText)
	}
}

func TestStripHTML_HandlesEmptyInput(t *testing.T) {
	if StripHTML("") != "" {
		t.Errorf("expected empty string for empty input")
	}
}

func TestStripHTML_DropsStyleBlocksEntirely(t *testing.T) {
	// AnkiConnect's rendered question prefixes the card CSS in a <style>
	// block. Plain tag-stripping would leak the CSS as raw text.
	inputFieldHTML := `<style>.card {
font-family: arial;
font-size: 20px;
text-align: center;
}</style>Translate:<br>The apple is bad`

	cleanedText := StripHTML(inputFieldHTML)

	expectedText := "Translate:\nThe apple is bad"
	if cleanedText != expectedText {
		t.Errorf("got %q, want %q", cleanedText, expectedText)
	}
}

func TestStripHTML_DropsScriptBlocksEntirely(t *testing.T) {
	inputFieldHTML := `<script>alert("hello")</script>Hello world`

	cleanedText := StripHTML(inputFieldHTML)

	expectedText := "Hello world"
	if cleanedText != expectedText {
		t.Errorf("got %q, want %q", cleanedText, expectedText)
	}
}
