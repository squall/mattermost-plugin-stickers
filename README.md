# Mattermost Stickers Plugin

A sticker packs management and picker plugin for [Mattermost](https://mattermost.com/).

## Features

- Sticker picker with pack management (accessible via channel header button or `/sticker` command)
- Upload individual stickers (PNG, GIF, WebP, JPEG)
- Import sticker packs from ZIP archives (supports APNG animations and sound effects)
- Send stickers in channels with animated preview
- Personal and global sticker packs
- Recent stickers for quick access

## Supported Formats

| Format | Type | Notes |
|--------|------|-------|
| PNG | Static image | Standard sticker format |
| APNG | Animated image | Animated PNG with loop playback |
| GIF | Animated image | Standard animated format |
| WebP | Static/Animated | Modern image format |
| JPEG | Static image | Photo-based stickers |
| MP3/M4A | Sound effect | Optional sound played on hover |

### Sticker Pack ZIP Format

You can import a batch of stickers by uploading a ZIP archive with the following structure:

```
pack.zip
├── productInfo.meta          # JSON metadata (required)
├── animation/                # Sticker images
│   ├── 1.png
│   ├── 2.png
│   └── ...
└── sound/                    # Optional sound effects
    ├── 1.m4a
    ├── 2.m4a
    └── ...
```

**`productInfo.meta` format:**

```json
{
  "title": { "en": "My Sticker Pack" },
  "stickers": [
    {
      "id": 1,
      "width": 320,
      "height": 320
    }
  ],
  "hasSound": true
}
```

- Image files should be named `{id}.png` inside the `animation/` folder
- Sound files (optional) should be named `{id}.m4a` inside the `sound/` folder
- APNG files are automatically detected and served with infinite loop playback

## Installation

### From Release

1. Download the latest `.tar.gz` from [Releases](https://github.com/squall/mattermost-plugin-stickers/releases)
2. Go to **System Console > Plugins > Plugin Management**
3. Upload the plugin archive
4. Enable the plugin

### From Source

```bash
# Build
make dist

# Deploy (requires environment variables)
export MM_SERVICESETTINGS_SITEURL=https://your-mattermost.com
export MM_ADMIN_TOKEN=your-admin-token
make deploy
```

## Usage

### Sticker Picker

- Click the sticker icon in the channel header, or
- Type `/sticker` in the message input

### Slash Commands

| Command | Description |
|---------|-------------|
| `/sticker` | Open sticker picker |
| `/sticker send <name>` | Send a sticker by name |
| `/sticker list` | List all available packs |
| `/sticker create-pack <name>` | Create a new sticker pack |

### Managing Stickers

- **Upload**: Click "Upload Sticker" in the picker footer
- **Import Pack**: Click "Import Pack" to import a ZIP archive
- **Delete Sticker**: Hover over a sticker and click the X button
- **Delete Pack**: Hover over a pack name and click the X button

## Configuration

| Setting | Default | Description |
|---------|---------|-------------|
| Max Sticker Size (KB) | 512 | Maximum file size per sticker |
| Max Stickers Per Pack | 50 | Maximum stickers in a single pack |
| Allow User Packs | true | Allow non-admin users to create packs |

## Development

### Prerequisites

- Go 1.21+
- Node.js 18+
- Mattermost Server 9.0+

### Build

```bash
make all        # Build server + webapp
make server     # Build server only
make webapp     # Build webapp only
make dist       # Build + package
```

### Test

```bash
make test           # Run all tests
make test-server    # Server tests only
make test-webapp    # Webapp tests only
```

## License

MIT License - see [LICENSE](LICENSE) for details.
