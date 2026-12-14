# Picotron

Picotron itself isn't managed here, only the bits around it.

## Install / update

`~/.local/bin/picotron-update`, maintained here in `dot_local/bin/executable_picotron-update` (it used to live in the shmup repo).

```sh
picotron-update setup     # once per machine: paste your personal Lexaloffle download link
picotron-update           # install or update to the latest version
picotron-update check | rollback | install 0.3.0d
```

Hotfix builds (`0.3.0d2`…) aren't in Lexaloffle's changelog, so `check` and `update` take the changelog's
version and probe the following ones with your link, picking the newest that exists.

The link (email/token) is stored in `~/.config/picotron-update/config` and never enters this repo.
On macOS it installs `/Applications/Picotron.app`. On Linux it installs to `~/.local/opt/picotron`,
links `~/.local/bin/picotron` and adds a launcher entry; the AUR package isn't used
(it needs the zip downloaded by hand and its version often lags behind).

## Config

`run_after_picotron-config.sh` appends missing `mount` lines to `picotron_config.txt`
(macOS: `~/Library/Application Support/Picotron/`, Linux: `~/.lexaloffle/Picotron/`).
Picotron rewrites that file itself, so it isn't tracked as a whole.
The script renders empty while the lines are there, so it only shows up in `chezmoi diff` when something is missing.

## Carts I like

Reinstall from inside Picotron's terminal. The ids come from the downloaded file names
(`name-version.p64.png`), so double-check the hexpop ones on the BBS if `load` fails.

| Cart | Command |
|---|---|
| Minebrusher | `load #minebrusher` |
| Pomodoro | `load #pomodoro` |
| Solitaire Suite | `load #solitaire_suite` |
| Task Monitor | `load #task_monitor` |
| Hexpop wallpaper | `load #hexpop` |
| Hexpop theme | `load #hexpop_theme` |
| SLATE editor | installer cart from https://github.com/scrapSavage/SLATE |

The old copies are in git history (tag `kickstart-final`) if a BBS id ever disappears.
