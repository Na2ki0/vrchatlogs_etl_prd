
# VRChat Pipeline ETL (WebSocket → NDJSON → GCS)

A small Go toolkit that:
- connects to the VRChat pipeline WebSocket
- writes incoming events as NDJSON files rotated hourly
- uploads completed NDJSON files to Google Cloud Storage (GCS)

> Secrets are NOT stored in the repo. All credentials are provided via environment variables.

## What’s inside

- `cmd/auth`  
  Login helper to verify 2FA (email OTP).  
  Requires `VRCHAT_USERNAME` and `VRCHAT_PASSWORD`.

- `cmd/logger`  
  Connects to `wss://pipeline.vrchat.cloud/` and writes NDJSON logs to `./logs/`.

- `cmd/uploader`  
  Uploads files from `./logs/ready/` to GCS and moves them to `./logs/sent/`.

## Requirements

- Go (tested on Raspberry Pi)
- VRChat account
- Google Cloud Storage bucket (and credentials available via Application Default Credentials)

## Setup

### 1) Environment variables

VRChat:
```bash
export VRCHAT_USERNAME="your_username"
export VRCHAT_PASSWORD="your_password"
export VRC_AUTH_TOKEN="your_vrc_pipeline_auth_token"
```

GCS:

```bash
export GCS_BUCKET_NAME="your_bucket_name"
```

> Notes:
>
> * `VRC_AUTH_TOKEN` is used for the pipeline WebSocket connection.
> * GCS authentication uses Application Default Credentials (ADC). Do not commit any credential files.

### 2) Run

2FA verify (email OTP):

```bash
go run ./cmd/auth
```

Logger:

```bash
go run ./cmd/logger
```

Uploader:

```bash
go run ./cmd/uploader
```

## Output directories

* `logs/`
  runtime output directory (tracked only with `.gitkeep`)
* `logs/ready/`
  completed NDJSON files ready to upload
* `logs/sent/`
  uploaded NDJSON files

## Security

* Do NOT commit generated NDJSON logs or credential files.
* This repo includes a `.gitignore` to prevent accidental uploads.

## License

MIT


