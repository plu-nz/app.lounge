# Lounge

Lounge is a Linux TV app for watching content from [Stremio addons](https://github.com/Stremio/stremio-addon-sdk) with a remote control, a gamepad, or a keyboard. It shows catalogs, details, episodes, and sources in a 10-foot interface and plays video with mpv inside the same window.

Website and downloads: [lounge.plu.nz](https://lounge.plu.nz/).

"Lounge" is a working name. The design takes inspiration from [Lumera](https://github.com/LumeraD3v/Lumera), an Android TV client, but Lounge is written from scratch and contains no Lumera code.

## Features

- Install, enable, reorder, and remove Stremio addons by URL. Cinemeta and OpenSubtitles v3 are installed on first launch.
- Add addons from a phone: a QR code opens a one-time page on the local network where you paste the addon link.
- Sign in with a Stremio account, either with a QR code or code confirmed on a phone, or with email and password. While signed in:
  - the addon list mirrors the account's collection, synced at sign-in, at every launch, and on demand;
  - the addon list is read-only in Lounge, so the account's addons are never changed;
  - continue watching and watched titles sync both ways with the account's library, by last modified time: newer progress on the account is never overwritten and nothing is deleted there. It syncs at sign-in, at launch, shortly after playback, and with Sync now in Settings;
  - only the auth key is stored, in `~/.config/lounge/account.json`.
- Home, Movies, and Series screens with catalog rows and a backdrop that follows the focused title.
- "View all" grids with genre filters, and search across every searchable catalog.
- Details for movies and series, with seasons, episodes, watched marks, and optional trailer previews that start muted by default.
- Sources in horizontal rows, one per addon, with quality and size. Movies show them when the title opens; series show them after you pick an episode from the horizontal episode row.
- Optional automatic source selection (Settings, "Source selection"): Lounge plays the best-ranked source when a title or episode opens, under a maximum resolution and size, a direct or torrent preference, and a minimum seeder count. Back cancels the pick, and the list shows when no source passes the rules.
- Direct HTTP streams and BitTorrent streams. Torrents are streamed by an embedded engine, so Stremio Service is not needed.
- In-window playback through libmpv, with controls over the video:
  - seek and pause;
  - audio and subtitle tracks, including addon subtitles;
  - automatic audio and subtitle choice from the preferred languages in Settings (subtitles always, off, or only when the audio is not in your language), and a manual track change is remembered for that series or movie;
  - audio output (stereo downmix, multichannel, or HDMI passthrough), night mode, audio device, and HDR tone-mapping to SDR, all in Settings;
  - playback speed;
  - switching sources while keeping the position.
- Playback pauses when you switch to another app. On Hyprland, overlays that take the keyboard, such as the Nexus panel, do not pause it.
- Follows the desktop's GTK theme, light or dark, including its accent color, and switches when the theme changes. The built-in Lounge colors stay available in Settings.
- Continue watching with resume. When resuming, Lounge prefers the last source used.
- Automatic next episode, using the same binge group when the addon provides one.
- Skip intro, recap, and credits: a button, automatic skipping, or off (Settings). Segments come from the video's chapters and, for series episodes, from [IntroDB](https://introdb.app); the credits button offers the next episode when there is one.
- Profiles: each person has their own watch progress, settings, addons, and Stremio account. A picker asks who is watching at launch when there is more than one profile; profiles are created, renamed, and deleted in Settings, and the rail has a quick switch. Existing data becomes the first profile automatically.
- English, Portuguese, and Spanish UI. The language follows the system unless one is chosen in Settings.

## Controls

| Key | Action |
| --- | --- |
| Arrows | Move focus. In the player with hidden controls, left and right seek 10 s |
| Enter (OK) | Select. In the player with hidden controls, pause and show the controls |
| Menu | In the player, show or hide the controls without pausing |
| Escape, Backspace, Back | Go back. In the player, back first hides the controls |
| Space | Pause or play |
| F11 | Toggle fullscreen |
| Media keys | Play, pause, next episode, seek |

Remote controls that present themselves as keyboards work as they are.

To see which keys a remote sends, run `LOUNGE_DEBUG=1 lounge`: every key press is logged as `ui: key=...`.

## Requirements

Lounge targets Linux with GTK 4, WebKitGTK 6.0, and libmpv 0.38 or later. To build it you need:

- Go 1.27 or later
- pnpm and Node.js
- the development files for `gtk4`, `webkitgtk-6.0`, `mpv` (libmpv), and `epoxy`

On Arch Linux and Omarchy:

```bash
sudo pacman -S --needed go pnpm gtk4 webkitgtk-6.0 mpv libepoxy
```

## Install

Download `lounge-linux-x86_64.tar.gz` from the [latest release](https://github.com/plu-nz/app.lounge/releases/latest), install the runtime libraries, and run the installer inside the archive:

```bash
sudo pacman -S --needed gtk4 webkitgtk-6.0 mpv libepoxy
tar -xzf lounge-linux-x86_64.tar.gz
cd lounge-*/ && ./install.sh
```

For YouTube trailer previews, optionally install `yt-dlp` on your PATH (`sudo pacman -S --needed yt-dlp` on Arch Linux). Direct trailer streams work without it. Use **Trailer preview** in Settings to choose Off, Muted, or With sound.

Release archives are built on Arch Linux for x86_64. To build from source instead, run the same script from the repository:

```bash
./scripts/install.sh
```

Either way, the script installs:

- `~/.local/bin/lounge`;
- a desktop entry (`nz.plu.lounge.desktop`);
- an icon.

Lounge starts fullscreen. Set `LOUNGE_WINDOWED=1` to start in a window.

## Develop

```bash
pnpm install
pnpm dev        # Vite with hot reload inside the app window
pnpm check      # TypeScript, go vet, and Go tests
pnpm build      # frontend/dist and build/lounge
```

The project layout and conventions are in [AGENTS.md](AGENTS.md).

## Data

- Settings, installed addons, and watch progress are stored as JSON per profile in `~/.config/lounge/profiles/<id>/`.
- Torrent data is kept in `~/.cache/lounge/torrents/` as a cache, so a stopped video resumes without downloading again. Settings sets a limit (5, 10, 20, 50 GB, or unlimited; 10 by default): when the cache grows past it, Lounge deletes the least recently used torrents, never the one playing. Settings also shows the cache size, can clear it, and can clear it whenever Lounge closes.
- Lounge does not seed.

## Releases and website

Pushing a `v*` tag runs [the release workflow](.github/workflows/release.yml): it builds Lounge in an Arch Linux container and publishes `lounge-linux-x86_64.tar.gz` with its SHA-256 sum through [scripts/package.sh](scripts/package.sh). The landing page in [site/](site/README.md) links to that archive and is deployed separately to lounge.plu.nz.
