# Google Drive Sync

Go 1.19+ CLI tool for bidirectional sync between a local folder and Google Drive.

## Build & Run

```bash
go build -o gdrive-sync ./cmd/gdrive-sync
./gdrive-sync [flags] <command>
```

Commands: `init`, `sync`, `watch`, `status`

Flags: `-config`, `-credentials`, `-token`, `-state`, `-v`

## Config (`config.yaml`)

```yaml
direction: "both"  # both, local_to_remote, remote_to_local
conflict_resolution: "newest"  # newest, local, remote
```

- `direction`: sync direction
  - `both` - sync both ways (default)
  - `local_to_remote` - only upload
  - `remote_to_local` - only download
- `conflict_resolution`: how to handle conflicts when file exists in both with different content

Deletions are synced based on direction (tracked via `state.yaml`).

## Key Files

- Binary: `./gdrive-sync` (not committed)
- Config: `config.yaml`
- Credentials: `credentials.json` (not committed)
- Token: `token.json` (generated, not committed)
- State: `state.yaml` (generated, not committed)

## Ignore

`credentials.json`, `token.json`, `state.yaml`, `gdrive-sync`, `*.log`

## Module

`gdrive-sync`

## Internal Packages

| Package | Purpose |
|---------|---------|
| `internal/auth` | OAuth2 authentication |
| `internal/config` | Config/state loading |
| `internal/drive` | Google Drive API client |
| `internal/local` | Local filesystem scanner |
| `internal/sync` | Sync logic and conflict resolution |
| `internal/logger` | Logging utilities |