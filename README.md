# stardew-saves · desktop

[![Quality gate status](https://sonarcloud.io/api/project_badges/measure?project=sd-saves_sd-saves-desktop&metric=alert_status&token=70e8e34b608c4e1096a55a65f7c6286bf818ab2e)](https://sonarcloud.io/summary/new_code?id=sd-saves_sd-saves-desktop)
[![Coverage](https://sonarcloud.io/api/project_badges/measure?project=sd-saves_sd-saves-desktop&metric=coverage&token=70e8e34b608c4e1096a55a65f7c6286bf818ab2e)](https://sonarcloud.io/summary/new_code?id=sd-saves_sd-saves-desktop)
[![Reliability Rating](https://sonarcloud.io/api/project_badges/measure?project=sd-saves_sd-saves-desktop&metric=reliability_rating&token=70e8e34b608c4e1096a55a65f7c6286bf818ab2e)](https://sonarcloud.io/summary/new_code?id=sd-saves_sd-saves-desktop)

Sync your Stardew Valley saves with Google Drive.

> **Fan project, unofficial.** Not affiliated with, sponsored by, or endorsed by ConcernedApe LLC.
> Stardew Valley® is a registered trademark of ConcernedApe LLC.

> **Status:** under development. OAuth login, save directory detection, i18n, CI, and test coverage are working; save sync and release pipeline are still pending.

## Related projects

| Project | Description | Stack |
|---|---|---|
| **desktop** (this) | Desktop application | Go |
| [android](https://github.com/<org>/android) | Android app | Kotlin |

## Requirements

- Go 1.24 or higher
- Linux with `xdg-open` (used to open the browser during login)
- A Google Cloud project with the Google Drive API enabled

## Google Cloud setup

1. Go to the [Google Cloud Console](https://console.cloud.google.com/) and create (or select) a project.
2. Under **APIs & Services → Library**, enable the **Google Drive API**.
3. Under **APIs & Services → OAuth consent screen**, configure the app and add your account as a **test user**.
4. Under **APIs & Services → Credentials**, create an **OAuth client ID** of type **Desktop app**.
5. Download the generated JSON and save it as `credentials.json` in the app config folder:
```bash
mkdir -p ~/.config/stardew-saves
mv ~/Downloads/client_secret_*.json ~/.config/stardew-saves/credentials.json
```

> **Note:** while the app is in **Testing** status on the consent screen, Google expires refresh tokens after 7 days, requiring a new login. For continuous use, publish the app (status **In production**).

## How to run

```bash
git clone git@github.com:<org>/desktop.git
cd desktop
make setup   # configures git hooks
go mod tidy
go run .
```

On first run, the browser opens for you to authorize Drive access. After that, the token is saved and subsequent runs skip the login.

## How authentication works

- Login uses the OAuth 2.0 flow for installed apps: a temporary server starts on `127.0.0.1` on a random port to receive the Google callback.
- The flow uses a random `state` (CSRF protection) and **PKCE**.
- The token is automatically refreshed when it expires, and the renewed version is saved to disk.
- If the refresh token is revoked (e.g. after 7 days in Testing mode, or manually via Google account settings), the app automatically triggers a new login instead of exiting with an error.
- The scope used is `drive.file`: the app can only see files it created itself. **Your other Drive files are inaccessible to the app.**

### Local files

| File | Contents | Permission |
|---|---|---|
| `~/.config/stardew-saves/credentials.json` | OAuth client credentials | — |
| `~/.config/stardew-saves/token.json` | Access token and refresh token | `0600` |

To **switch accounts** or force a new login, delete the token:

```bash
rm ~/.config/stardew-saves/token.json
```

## Structure

```
.
├── cmd/sd-saves/main.go
├── internal/
│   ├── config/
│   │   ├── config.go          # INI config load/create with defaults
│   │   └── saveDirectory.go   # auto-detects the Stardew Valley saves folder
│   ├── drive/
│   │   └── auth/
│   │       ├── auth.go        # token load/save and authenticated client
│   │       └── login.go       # browser login flow (callback, state, PKCE)
│   └── locale/
│       ├── locale.go          # i18n bundle and T() helper
│       └── locales/           # TOML translation files (en, pt-BR)
└── Makefile                   # setup, test, build targets
```

## Roadmap

- [x] Google OAuth login
- [x] Locate the game saves folder (`~/.config/StardewValley/Saves` on Linux)
- [x] Automated tests
- [x] CI pipeline
- [x] Internationalization (i18n)
- [ ] Upload saves to Drive
- [ ] Download saves from Drive
- [x] Automatic re-login when refresh token is revoked (`invalid_grant`)
- [ ] Windows support
- [ ] Release pipeline with downloadable binaries

## Legal notice

This is an independent, free, and open-source fan project. It is not affiliated with, sponsored by, or endorsed by ConcernedApe LLC.

Stardew Valley® and ConcernedApe™ are trademarks of ConcernedApe LLC. This project does not use any logos, artwork, sprites, or other game assets; the game name is used solely to indicate compatibility.

Synced saves belong to you and are stored in your own Google Drive account.
