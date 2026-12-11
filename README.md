# track

A small CLI shipping tracker written in Go as a learning project, with a independent like usable library using the Ship24 API that can be slotted into projects, Paste a tracking number, and you'll get the status and full event history right in your terminal via the Ship24 API, which includes thousands of carries. 

```sh 
~
> track hiimtrackingnumber
    status:    in_transit
    service:    USPS Ground Advantage™

    Dec 08 16:39    Shipment received, Package Acceptance Pending    Dead Fresh, Carlton 12345
    Dec 08 09:25    Shipping Label Created Dead Fresh, Carlton 12345
``` 

## Install 

**Quick install** (needs Go 1.22+): 
`curl -fsSL https://raw.githubusercontent.com/edwrdq/tracker/main/install.sh | sh`

Or with Go directly: 
`go install github.com/edwrdq/tracker/cmd/track@latest`
(make sure `$(go env GOPATH)/bin` is on your `PATH`)

## Setup

`track` uses the Ship24 Tracking API, which has a free tier 

1. Sign up at ship24.com 
2. Subscribe to the free Tracking API plan 
3. Set it as an environment variable

```sh 

    # bash / zsh 
    export SHIP24_API_KEY="apik..."

    # fish
    set -Ux SHIP24_API_KEY apik...
```

## Usage

```sh
track get <tracking-number>              # look up a package once, without saving it
track add <tracking-number> -n stickers  # save a package with a nickname
track ls                                 # refresh + list all saved packages (in parallel!)
track ls --offline                       # show saved data instantly, no API calls
track rm stickers                        # remove by name or tracking number
```

spaces and dashes are automatically stripped so you can paste numbers however theyre formatted
saved packages live in `~/.config/track/packages.json`.

> [!NOTE]
> the first time you track a number, Ship24 may still be fetching it from the carrier and show `pending` with no events. Give it a few minutes and run it again, retracking a number doesnt use quota.

## How it's built

```
cmd/track/ the cli 
ship24/ a small Ship24 client library, importable 
internal/store/ local cache (soon!!) 
``` 
 - standard library only for http + json 
 - tracking numbers are normalized and validated locally as to not burn quota

## Roadmap 
- [x] `track add` / `track ls` — save packages and see/load them all at once
- [x] local cache so `ls` is instant
- [ ] Colors + a progress bar on deliveries
- [ ] `track check` for cron, only printing when something changes 
- [ ] `--json` output for scripting 
- [ ] `track login` to store your key in `~/.config/track` instead of env variables 

## Why
built for Hack Club Voyage, also to learn/explore Go


