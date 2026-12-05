# Cybersecurity tips sound generator for elderly

- whatsapp clone frontend, displaying audio generated files from the backend
- mainly a backend app, generating convincing, helpful information about scams.
# frontend Typescript (Angular)

- pagination
- mobile first view
- flexbox
- simulated chat screen, goal is to demonstrate and play the created audio

# backend go
## NewsMaker package
- cron job 23h frequency
- fetch bulletins from here:
    -https://www.scamshield.gov.sg/resources/scam-bulletins/
- for each item in feed:    
    - LLM digests posters and creates new entry in db, creates audio based on the following prompt:
        generate with the following voices:
            - chinese singaporean uncle
            - chinese singaporean auntie
            - malay singaporean uncle
            - malay singaporean auntie
            - tamil singaporean uncle
            - tamil singaporean auntie
        in 2 tones each - urgent and relaxed
        - start with "eh, did you hear?" in a singaporean accent.
# .gitignore
- ensure env variables are protected

---

## System Architecture

```mermaid
flowchart LR
    subgraph External["External Sources & AI"]
        SS["ScamShield Bulletins RSS & PDF Posters"]
        GemDigest["Gemini Multimodal (gemini-3.5-flash-lite)"]
        GemTTS["Gemini Native TTS (gemini-3.8-flash-lite-tts, en-SG)"]
    end

    subgraph Backend["Go Backend & NewsMaker"]
        Cron["NewsMaker Scheduler (23h Cron / Cloud Scheduler)"]
        Scraper["ScamShield RSS + PDF Poster Downloader"]
        WAV["24kHz PCM to WAV Encoder"]
        API["Go HTTP Server (/api/* + Static SPA)"]
    end

    subgraph Storage["Persistence Layer"]
        PG[("PostgreSQL / Cloud SQL (Bulletins & Transcripts)")]
        S3[("MinIO / GCS S3 Bucket (12 WAV Clips per Bulletin)")]
    end

    subgraph Frontend["Angular Two-Pane WhatsApp App"]
        Studio["Left Pane: Voice Studio (Paginated Bulletins, 6 Personas, Urgent/Relaxed)"]
        Chat["Right Pane: Family Group Chat (Voice Player, Auto Typing Replies, ScamShield Card)"]
    end

    Cron -->|"Every 23h or Manual Sync"| Scraper
    SS -->|"RSS XML + PDF Bytes"| Scraper
    Scraper -->|"Multimodal Poster Digest"| GemDigest
    GemDigest -->|"Summary + 12 Personal Scripts"| PG
    GemDigest -->|"Elderly SG Director's Notes"| GemTTS
    GemTTS -->|"12 Audio Streams"| WAV
    WAV -->|"Upload .wav Objects"| S3
    WAV -->|"Index Object Keys"| PG

    Studio -->|"GET /api/bulletins?page=N"| API
    API -->|"Query Metadata"| PG
    Studio -->|"Send Voice Note"| Chat
    Chat -->|"GET /api/bulletins/:id/audio"| API
    API -->|"Stream WAV"| S3
```

---

## Project Structure

- `backend/` — Go HTTP server, `internal/newsmaker` (23h cron + ScamShield RSS/PDF scraper), `internal/gemini` (`gemini-3.5-flash-lite` PDF digest + `gemini-3.8-flash-lite-tts` elderly `en-SG` voice synthesis), `internal/store` (PostgreSQL + S3/MinIO/GCS)
- `frontend/` — Angular 19 two-pane Flexbox UI: **ScamShield Voice Studio** (left) + **WhatsApp Family Group Chat** (right) with automatic 3-second elderly `...` typing replies
- `scripts/` — Utilities to pre-generate and cache the 12 elderly Singaporean `.wav` clips locally (`frontend/public/sample/`)
- `docker-compose.yml` — Local PostgreSQL 16 and MinIO (`scamshield-audio` bucket)
- `Dockerfile` & [`CLOUD_RUN.md`](./CLOUD_RUN.md) — Multi-stage production container and Google Cloud Run deployment guide

## Quick Start (Local)

1. **Configure environment variables**
   ```bash
   cp .env.example .env
   # Add your GEMINI_API_KEY in .env (never commit .env or /configs)
   ```

2. **Start PostgreSQL & MinIO**
   ```bash
   docker compose up -d
   ```

3. **Run the Go backend**
   ```bash
   cd backend
   go mod tidy
   go test ./...
   go run ./cmd/server
   ```
   The API listens on `http://localhost:8080`:
   - `GET /healthz`
   - `GET /api/personas`
   - `GET /api/bulletins?page=1&limit=3`
   - `GET /api/bulletins/{id}/audio?persona=chinese_uncle&tone=urgent`
   - `POST /api/newsmaker/run` (manual sync / Cloud Scheduler webhook)

4. **Run the Angular frontend**
   ```bash
   cd frontend
   npm install
   npm start
   ```
   Open `http://localhost:4200` on desktop or mobile viewport.

## Live Cloud Run Deployment

- **Live App URL (Singapore `asia-southeast1`)**: https://scamshield-family-chat-896896264093.asia-southeast1.run.app
- **Alternate Cloud Run URL**: https://scamshield-family-chat-ynkx22gdzq-as.a.run.app

See [`CLOUD_RUN.md`](./CLOUD_RUN.md) for both:
- **Option A (1-Command Instant Demo)**: `gcloud run deploy scamshield-family-chat --source . --region asia-southeast1 --allow-unauthenticated --set-env-vars="STANDALONE_DEMO=true"`
- **Option B (Full Production Stack)**: Cloud Run + Cloud SQL for PostgreSQL + Google Cloud Storage (S3 Interop) + Secret Manager + Cloud Scheduler (`0 */23 * * *`).
