# Deploying to Google Cloud Run

This repository includes a unified multi-stage [`Dockerfile`](./Dockerfile) that compiles both the **Angular 19 WhatsApp UI** (including the 12 cached elderly Singaporean `.wav` samples) and the **Go 1.23 backend** into a single lightweight Alpine container listening on `$PORT` (`8080`).

Because `BulletinService` automatically switches from `http://localhost:8080` (during local `ng serve`) to same-origin `/api/...` in production, you only need **one Cloud Run service** (`asia-southeast1` Singapore recommended) with zero CORS hassle.

---

## Option A: Instant 1-Command Demo Deploy (Zero Database Setup)

If you want a live public HTTPS URL for your hackathon demo immediately—serving the two-pane WhatsApp family chat UI and all 12 pre-generated Gemini elderly Singaporean voice clips—enable `STANDALONE_DEMO=true`:

```bash
gcloud config set project YOUR_GCP_PROJECT_ID

gcloud run deploy scamshield-family-chat \
  --source . \
  --region asia-southeast1 \
  --allow-unauthenticated \
  --port 8080 \
  --set-env-vars="STANDALONE_DEMO=true"
```

Cloud Build builds the root `Dockerfile` remotely (no local Docker or Go installation required) and outputs your `https://scamshield-family-chat-xxxx.asia-southeast1.run.app` URL.

---

## Option B: Full Production Stack (Cloud Run + Cloud SQL + GCS S3 + Cloud Scheduler)

For live ScamShield PDF ingestion, PostgreSQL persistence, Google Cloud Storage audio hosting, and automated 23-hour `NewsMaker` runs:

### 1. Store Secrets in Secret Manager
Never bake `.env` or API keys into container images (`.dockerignore` excludes `.env*` and `configs/`).

```bash
# Gemini API key
printf "%s" "YOUR_GEMINI_API_KEY" | gcloud secrets create gemini-api-key --data-file=-

# Create a GCS bucket in Singapore and generate S3-compatible HMAC keys
gcloud storage buckets create gs://YOUR_AUDIO_BUCKET --location=asia-southeast1
gcloud storage hmac create YOUR_SERVICE_ACCOUNT_EMAIL
# Store HMAC Access Key & Secret in Secret Manager as s3-access-key and s3-secret-key
```

### 2. Provision Cloud SQL for PostgreSQL
Create a Cloud SQL PostgreSQL 16 instance (`scamshield-pg` in `asia-southeast1`), create database `scamshield` and user `scamshield`, and store its Cloud SQL Unix-socket `DATABASE_URL` in Secret Manager (`database-url`):

```text
postgres://scamshield:YOUR_DB_PASS@/scamshield?host=/cloudsql/PROJECT_ID:asia-southeast1:scamshield-pg
```

### 3. Deploy Full-Stack Service to Cloud Run
Note: Set `NEWSMAKER_RUN_ON_BOOT=false` when scaling horizontally, and trigger `POST /api/newsmaker/run` via **Cloud Scheduler** so scale-to-zero never drops the 23-hour cron job.

```bash
gcloud run deploy scamshield-family-chat \
  --source . \
  --region asia-southeast1 \
  --allow-unauthenticated \
  --port 8080 \
  --timeout 300 \
  --memory 512Mi \
  --add-cloudsql-instances="PROJECT_ID:asia-southeast1:scamshield-pg" \
  --set-env-vars="STANDALONE_DEMO=false,S3_ENDPOINT=storage.googleapis.com,S3_BUCKET=YOUR_AUDIO_BUCKET,S3_REGION=asia-southeast1,S3_USE_SSL=true,GEMINI_DIGEST_MODEL=gemini-3.5-flash-lite,GEMINI_TTS_MODE=tts,GEMINI_TTS_MODEL=gemini-3.8-flash-lite-tts,NEWSMAKER_RUN_ON_BOOT=false" \
  --set-secrets="GEMINI_API_KEY=gemini-api-key:latest,DATABASE_URL=database-url:latest,S3_ACCESS_KEY=s3-access-key:latest,S3_SECRET_KEY=s3-secret-key:latest"
```

### 4. Schedule the 23-Hour `NewsMaker` Cron with Cloud Scheduler
Because Cloud Run scales idle instances to zero, pair `POST /api/newsmaker/run` with Cloud Scheduler:

```bash
gcloud scheduler jobs create http scamshield-newsmaker-23h \
  --location=asia-southeast1 \
  --schedule="0 */23 * * *" \
  --uri="https://YOUR_CLOUD_RUN_URL/api/newsmaker/run" \
  --http-method=POST \
  --attempt-deadline=300s
```
