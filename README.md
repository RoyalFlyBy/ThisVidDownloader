# ThisVidDownloader

Downloads from ThisVid. Built on [go-thisvid](https://github.com/RoyalFlyBy/go-thisvid) and [go-downloader](https://github.com/BRUHItsABunny/go-downloader).

```
go build ./cmd/thisvid_downloader
# or cross-compile everything into dist/:
_resources/scripts/build.sh
```

`go-thisvid` and `go-downloader` are private modules, so set `GOPRIVATE=github.com/RoyalFlyBy/*,github.com/BRUHItsABunny/go-downloader` and have git credentials before building.

| To | Run |
|---|---|
| Download a video | `thisvid_downloader <url, path or slug>` |
| Download a list, one per line | `thisvid_downloader --list urls.txt` |
| Download the 10 newest public videos of a member | `thisvid_downloader --member <url or id> --amount 10` |
| Download 25 videos of a playlist, skipping 5 | `thisvid_downloader --playlist <url or id> --amount 25 --offset 5` |
| Pick a quality | `--quality uhd`, `--quality hd` or `--quality sd` (or a list like `uhd,hd`) |
| See the streams of a video | `--list_formats` |
| Choose the names | `--namefmt "{uploader}/{title} [{id}]"` |
| Download faster | `--threads 4` |
| Use it from another program | `--progress json` |
| Get the latest version | `thisvid_downloader update`, or `update --check` to only look |

`--help` has everything. An input that starts with a dash goes after `--`.

## Flags

Besides the site's own flags below, the base provides `--output`, `--namefmt`, `--threads`, `--segment_threads`, `--retries`, `--amount`, `--offset`, `--proxy`, `--timeout`, `--cutoff`, `--progress`, `--debug`, `--ffmpeg_path`, `--ip_check`, `--list_formats`, `--update_check` and `--version`. Run `--help` for their defaults.

Site flags:

| Flag | Meaning |
|---|---|
| `--video` | video page URL, `/videos/<slug>/` path or bare slug |
| `--list` | text file with one video URL/slug per line (`#` comments allowed) |
| `--member` | member profile URL or numeric id (public videos, newest first) |
| `--playlist` | playlist URL or numeric id |
| `--quality` | `uhd`, `hd` or `sd`, best first as `uhd,hd`; default is the best stream |
| `--pid` | prepend `[<id>] ` to file names |
| `--cookies` | raw Cookie header for private (friends-only) videos |

Compared with the earlier version of this downloader, `--quality` now takes a quality name instead of a stream index, and `--threads` defaults to 1 like every other go-downloader program (pass `--threads 4` to match the old default).

### File names

The default is `<uploader> - <title><ext>`, falling back to the slug when the page has no title. `--namefmt` can use `{id}`, `{title}`, `{now}`, `{index}`, `{uploader}` and `{quality}`; a slash makes a folder. The extension is added.

### Private (friends-only) videos

A private page has metadata but no player unless the session is allowed to watch it. Log in to the site, copy the request's Cookie header from your browser and pass it:

```sh
thisvid_downloader --video="..." --cookies="PHPSESSID=...; kt_tcookie=1"
```

A private item in a `--member` or `--playlist` run is reported as failed and the rest of the collection still downloads.

## Development

```sh
gofmt -w .
go vet ./...
go test ./...
go run ./cmd/thisvid_downloader --help
go run ./cmd/thisvid_downloader version --update_check=false
```

Tests use a fake library and a local HTTP server, so they need no network. Only a run against the real site shows whether ThisVid still works as the client library expects.

The repo ships linting and vulnerability checks in `.golangci.yml` and `.github/workflows/checks.yml`. To run them as git hooks in a clone, enable them once (they need `golangci-lint` v2 and `govulncheck` on `PATH`):

```sh
git config core.hooksPath .githooks
```

## Known bugs

* Stream URLs are signed and expire; a very long paused download may need to be restarted to get fresh URLs. Partial files resume.
* A private video with no stream is skipped in collections, so `--amount=N` can yield fewer files.
