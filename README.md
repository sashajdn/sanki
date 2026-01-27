# Sanki

A Go CLI tool and Claude skill for creating Anki flashcards via AnkiConnect.

## Features

- Create Anki flashcards directly from the command line
- Claude skill (`/anki`) for AI-assisted flashcard generation
- Summarizes key learning points into effective flashcards
- Supports multiple cards with approval workflow
- Text-based cards with optional ASCII diagrams

## Installation

### Prerequisites

- Go 1.21 or later
- Anki Desktop with [AnkiConnect](https://ankiweb.net/shared/info/2055492159) addon

### Build and Install

```bash
make install
```

This installs `sanki` to `/usr/local/bin/`.

### AnkiConnect Setup

See [SETUP.md](SETUP.md) for detailed AnkiConnect installation instructions.

Quick start:
1. Open Anki → Tools → Add-ons → Get Add-ons
2. Enter code: `2055492159`
3. Restart Anki

## Usage

### CLI Commands

```bash
# Check if AnkiConnect is running
sanki ping

# List available decks
sanki decks

# Add a flashcard
sanki add --deck "llm-generated" --front "What is HTTP 418?" --back "I'm a teapot"

# Add with tags
sanki add --deck "Programming" --front "Question" --back "Answer" --tags "go,concurrency"

# Add from JSON (useful for multi-line content)
echo '{"front": "Question", "back": "Answer", "tags": ["tag1"]}' | sanki add --deck "MyDeck" --json
```

### Claude Skill

The `/anki` command is available in Claude Code when working in this repository.

**Usage:**
- `/anki` - Creates flashcards from recent conversation context
- "turn that into a flashcard" - Natural language trigger
- "create an anki card about X" - Explicit topic

**Workflow:**
1. Claude analyzes the context or provided content
2. Generates concise flashcard(s)
3. Presents each card for your approval
4. Creates approved cards via `sanki add`

**Flashcard Principles:**
- Keep cards atomic (one concept per card)
- Use active recall format (questions, not fill-in-the-blank)
- As few cards as possible to capture the topic
- Lean toward fewer cards rather than more

## Configuration

Config file: `~/.config/sanki/config.yaml`

```yaml
anki_connect_url: "http://localhost:8765"
default_deck: "llm-generated"
```

## Project Structure

```
sanki/
├── cmd/sanki/main.go         # CLI entry point
├── internal/
│   ├── anki/client.go        # AnkiConnect HTTP client
│   └── config/config.go      # Config file handling
├── .claude/commands/anki.md  # Claude skill definition
├── Makefile
├── SETUP.md                  # AnkiConnect setup guide
└── README.md
```

## Troubleshooting

**"AnkiConnect is not running"**
- Ensure Anki Desktop is open
- Verify AnkiConnect addon is installed and enabled
- Check port 8765 is not blocked

**"Deck not found"**
- Run `sanki decks` to list available decks
- Create the deck in Anki first, or let AnkiConnect create it

## License

MIT
