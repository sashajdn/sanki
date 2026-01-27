# AnkiConnect Setup Guide

This guide walks you through setting up AnkiConnect, which allows `sanki` to communicate with Anki Desktop.

## Prerequisites

- [Anki Desktop](https://apps.ankiweb.net/) installed on your computer

## Installing AnkiConnect

### Method 1: From Anki (Recommended)

1. Open Anki Desktop
2. Go to **Tools** → **Add-ons**
3. Click **Get Add-ons...**
4. Enter the code: `2055492159`
5. Click **OK**
6. Restart Anki

### Method 2: Manual Installation

1. Download the addon from [AnkiConnect GitHub](https://github.com/FooSoft/anki-connect)
2. Place the `ankiconnect` folder in your Anki addons directory:
   - **macOS**: `~/Library/Application Support/Anki2/addons21/`
   - **Linux**: `~/.local/share/Anki2/addons21/`
   - **Windows**: `%APPDATA%\Anki2\addons21\`
3. Restart Anki

## Verifying Installation

1. Make sure Anki Desktop is running
2. Run: `sanki ping`
3. You should see: `AnkiConnect is running (version X)`

If you get a connection error, ensure:
- Anki Desktop is running
- AnkiConnect addon is enabled (check Tools → Add-ons)
- No firewall is blocking localhost:8765

## Configuration

AnkiConnect runs on `http://localhost:8765` by default. If you need to change this:

1. In Anki, go to **Tools** → **Add-ons**
2. Select **AnkiConnect**
3. Click **Config**
4. Modify the settings as needed

If you change the port, update your `sanki` config:

```yaml
# ~/.config/sanki/config.yaml
anki_connect_url: "http://localhost:YOUR_PORT"
```

## CORS Configuration (Optional)

If you're using AnkiConnect from a web application, you may need to configure CORS. The default config allows all origins. To restrict:

```json
{
    "webCorsOriginList": ["http://localhost"]
}
```

## Troubleshooting

### "Connection refused" error

- Ensure Anki Desktop is running
- Check if another application is using port 8765
- Try restarting Anki

### "Permission denied" or similar

On some systems, you may need to allow Anki through your firewall for localhost connections.

### Card not appearing

- Check if the deck exists: `sanki decks`
- Verify Anki is synced and not showing a filtered/custom study deck
- Try pressing 'D' in Anki to go to the deck browser

## Further Resources

- [AnkiConnect Documentation](https://foosoft.net/projects/anki-connect/)
- [AnkiConnect GitHub](https://github.com/FooSoft/anki-connect)
- [Anki Manual](https://docs.ankiweb.net/)
