# undo

`undo` is a small Go web app for `LBTI 关系类型测试`: an MBTI-style relationship tendency quiz that produces a type code, relationship concentration score, 16-type result, trigger patterns, and small self-calibration tasks.

## Run locally

```bash
go run ./cmd/undo
```

The server listens on `:8080` by default.

To use a different address:

```bash
UNDO_ADDR=:9090 go run ./cmd/undo
```

Then open [http://localhost:8080](http://localhost:8080).

If the environment provides a `PORT` variable, the app binds to `0.0.0.0:$PORT` automatically. This is useful for platforms like Render.

## Shareable deployment (Render)

### 1. Push to GitHub

Push this repo to GitHub and make sure your default branch is up to date.

### 2. Create the Render web service

1. Open [Render Dashboard](https://dashboard.render.com).
2. Click **New** → **Blueprint**.
3. Connect the GitHub repo and select this project.
4. Render detects the root `render.yaml` and creates one Docker-based web service.
5. Confirm the settings and create the service.

This repo already includes:

- `render.yaml`
- `Dockerfile`
- automatic binding to `PORT`
- a health check endpoint at `/healthz`

When the first deploy finishes, open the generated `https://<service>.onrender.com` URL.
`/healthz` should return plain `ok`.

### 3. Enable continuous deployment

This repo includes GitHub Actions CI in `.github/workflows/ci.yml` and configures Render with `autoDeployTrigger: checksPass`.

That means the flow is:

1. push to `main`
2. GitHub Actions runs `go test ./...`
3. Render deploys only after checks pass

If you want Render to deploy immediately on every commit instead, change `render.yaml` to:

```yaml
autoDeployTrigger: commit
```

### 4. Add a shareable custom domain

1. In Render, open your web service.
2. Go to **Settings** → **Custom Domains** → **Add Custom Domain**.
3. Enter your domain or subdomain, such as `lbti.yourdomain.com`.
4. Add the DNS record Render shows at your DNS provider.
5. Return to Render and click **Verify**.

Render keeps the default `onrender.com` address and can also serve your custom domain over HTTPS automatically.

The app includes:

- a public quiz site at `/`
- an admin stats API at `/api/admin/stats`

Admin counters (`pageViews`, `completedReports`) are persisted to `data/admin-stats.json` on disk (created automatically). They survive normal process restarts. Override the path with `LBTI_STATS_FILE` if you mount a volume (recommended on hosts where the container filesystem is ephemeral across redeploys).

## What is stored locally

The app keeps its state in browser `localStorage` under `lbti-state-v3`.
It stores:

- selected quiz answers
- the latest generated result
- completion timestamp

No external services or databases are required.

## Project layout

- `cmd/undo`: startup entrypoint
- `internal/lovebrain`: quiz questions, scoring, diagnoses, complications, and self-rescue tasks
- `internal/web`: HTTP server and embedded assets
- `docs/superpowers/specs`: design notes
- `docs/superpowers/plans`: implementation plan
