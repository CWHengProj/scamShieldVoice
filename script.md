# ScamShield Family Voice — 3-Minute Demo & Stage Pitch Script

> **Format Target:** Works identically for **Prelims Video Submission** (4:00–5:00 pm, ≤ 3:00 min) and **Finals Stage Pitch** (5:00–5:45 pm, 3:00 min strict, **no Q&A**).

---

## 1. Prize & Judging Alignment Matrix

| Category / Criterion | How Our Demo Explicitly Hits It | Timestamp |
| :--- | :--- | :--- |
| **Track: Builder (Technical Developers)** *(or Novice)* — **\$1,500 / \$1,000** | End-to-end Go `NewsMaker` ingestion + Angular 19 two-pane Flexbox app + PostgreSQL + S3/GCS + unified multi-stage Docker container on **Google Cloud Run**. | `0:45 – 2:45` |
| **Special Award 05: Best Use of Gemini Audio (\$500)** | Synthesizes **12 distinct elderly Singaporean voices** (Chinese, Malay, Tamil Uncle & Auntie × Urgent & Relaxed) starting with *"Eh, did you hear?"* using Gemini Audio (`en-SG` conditioning + Director's Notes). | `0:15 – 1:40`, `2:15 – 2:45` |
| **Special Award 07: Best Use of Gemini 4 (\$500)** | Architected, debugged, and iteratively prompt-engineered end-to-end with **Gemini 4** (converting dense government PDFs into natural Singlish family warnings without ad-speak). | `1:40 – 2:15` |
| **Special Award 06: Best Use of Managed Agents (\$500)** | Autonomous **`NewsMaker` background agent** (23h Cloud Scheduler cron + multimodal PDF scraper/digester) + multi-step agentic build workflow. | `1:40 – 2:15` |
| **Judge Pillar 1: Wow Factor** | Hearing an authentic 70-year-old Singaporean Uncle/Auntie warn about S\$57.8M scam losses in Singlish inside a family WhatsApp group—and watching *Ah Ma* & *Ah Gong* type `...` and reply in 3 seconds. | `0:00 – 0:45` |
| **Judge Pillar 2: Execution** | Live end-to-end walkthrough on the **deployed Cloud Run URL**—paginating bulletins, picking persona + tone, sending to chat, playing real Gemini `.wav` audio, and opening the official ScamShield PDF. | `0:45 – 1:40` |
| **Judge Pillar 3: Use of Gemini & Google Services** | Clear breakdown of **Gemini Multimodal** (PDF poster → 12 personal scripts), **Gemini Native TTS** (`en-SG` audio), **Cloud Run**, **Cloud Scheduler**, **Cloud SQL**, **Cloud Storage**, and **Secret Manager**. | `1:40 – 2:15` |
| **Judge Pillar 4: Technical Merit** | Solving `en-US` accent drift via `languageCode: "en-SG"` + `# AUDIO PROFILE / DIRECTOR'S NOTES`, plus wrapping raw headerless 24 kHz 16-bit PCM bytes into `RIFF/WAVE` streams in Go—verified with automated tests. | `2:15 – 2:45` |

---

## 2. Pre-Demo Checklist (Before Recording / Stepping on Stage)

- [ ] **Live Cloud Run URL** open in Tab 1 (zoom at `110%`, system audio unmuted and tested).
- [ ] **Public GitHub Repository** open in Tab 2 scrolled to the **Mermaid System Architecture** diagram in `README.md`.
- [ ] Left pane (**ScamShield Voice Studio**) has **Issue 11 — Scam Mules & Easy Money Traps**, **Chinese Uncle (`Uncle Ah Seng`)**, and **Urgent** selected.
- [ ] Stopwatch set to **2:50** (10-second safety buffer since Finals has **no Q&A**).

---

## 3. Minute-by-Minute Script (2:50 Runtime)

### `[0:00 – 0:45]` Hook & Wow Factor — *Why PDFs Fail Elderly Parents, and What Works*

* **[SCREEN / ACTION]:**
  * Start on the **Live Cloud Run URL** showing the two-pane app: **ScamShield Voice Studio** on the left, **Ah Gong & Ah Ma Family** WhatsApp group chat on the right.
  * At `0:15`, click **Send Voice Note to Family Chat →** (or the green WhatsApp send arrow).
  * Immediately click **▶ Play** on Uncle Ah Seng's voice note so judges hear the first 10–12 seconds of *"Eh, did you hear? Just in October alone, over three thousand three hundred scam cases, fifty-seven point eight million dollars gone lah!..."*
  * Point cursor at the animated `...` typing bubble as **Ah Ma** and **Ah Gong** automatically reply within 3 seconds (*"Oh I see! Good thing this is from ScamShield, very clear."*).

* **[SPOKEN SCRIPT]:**
  > "In October alone, Singaporeans lost **57.8 million dollars** across more than **3,300 scam cases**. ScamShield publishes fantastic monthly PDF bulletins to warn the public—but let’s be honest: our 70-year-old Ah Gong and Ah Ma don't read government PDFs. You know what they *do* listen to every single morning? **WhatsApp voice notes forwarded by fellow uncles and aunties.**
  >
  > Meet **ScamShield Family Voice**—running live right now on **Google Cloud Run**. Watch what happens when I share November’s ScamShield bulletin into our family chat as **Uncle Ah Seng** in an **Urgent** tone:
  >
  > *(Let audio play for ~10s: 'Eh, did you hear?...')*
  >
  > Notice two things: it sounds like a real elderly Singaporean family member—not a corporate ad—and at the bottom, it attaches the verified ScamShield source card while simulating how elderly relatives digest and acknowledge it in real time."

---

### `[0:45 – 1:40]` Execution — *One Complete Working Flow on Live Cloud Run*

* **[SCREEN / ACTION]:**
  * In the left **ScamShield Voice Studio** pane, click **Next** / **Prev** on the pagination bar to show paginated ScamShield bulletins.
  * Select **Issue 11**, switch Persona from **Chinese Uncle** to **Malay Auntie (`Mak Cik Aminah`)** or **Tamil Uncle (`Uncle Muthu`)**, and switch Tone to **Relaxed**.
  * Click **Send Voice Note to Family Chat →**.
  * Click **▶ Play** for 6–8 seconds so judges hear the contrast in persona, gender, ethnicity, and calm kopi-chat pacing—still starting with *"Eh, did you hear?"* and ending with *"I heard it from ScamShield."*
  * Click **Hide/Read transcript** and hover over **View official ScamShield bulletin ↗**.

* **[SPOKEN SCRIPT]:**
  > "Let’s run the full user flow on our deployed Cloud Run app. On the left **Voice Studio** pane, caregivers or community volunteers browse paginated official ScamShield bulletins.
  >
  > Every single bulletin is pre-synthesized into **12 distinct elderly Singaporean voices**—Chinese, Malay, and Tamil uncles and aunties—each available in **Urgent** warning mode or **Relaxed** kopi-chat mode.
  >
  > Let’s switch to **Mak Cik Aminah** in a **Relaxed** tone and send it into the chat:
  >
  > *(Play 6–8s of Mak Cik Aminah's audio)*
  >
  > Every clip gets straight to the point with concrete facts from the PDF—like scammers borrowing SIM cards, Singpass, or asking youths to collect cash and gold, and the 10-year jail penalty—and closes naturally with *'I heard it from ScamShield'*, paired with a readable transcript and direct link to the official government PDF."

---

### `[1:40 – 2:15]` Use of Gemini & Google Services — *How the Stack Fits Together*

* **[SCREEN / ACTION]:**
  * Switch briefly to **Tab 2 (`README.md` Mermaid System Architecture diagram)** on GitHub, tracing left-to-right with the cursor.

* **[SPOKEN SCRIPT]:**
  > "Here is how **Gemini** and **Google Cloud** power the entire pipeline behind the scenes:
  >
  > First, our Go **`NewsMaker`** package runs on a **23-hour schedule**—triggered in production by **Google Cloud Scheduler**—scraping ScamShield’s RSS feed and downloading the raw multi-page PDF posters.
  >
  > Second, **Gemini Multimodal (`gemini-3.5-flash-lite`)** reads the visual PDF poster directly—no brittle OCR—extracting statistics, scammer tactics, and penalties, and writing 12 culturally tailored Singlish scripts without robotic PSA filler.
  >
  > Third, **Gemini Native Audio TTS (`gemini-3.8-flash-lite-tts`)** synthesizes all 12 elderly voice clips, which our Go server stores in **Cloud Storage** via S3 interoperability, indexes in **Cloud SQL for PostgreSQL**, protects via **Secret Manager**, and serves alongside our **Angular** frontend from a single multi-stage container on **Google Cloud Run**."

---

### `[2:15 – 2:45]` Technical Merit — *The Hard Problems We Solved & Verified*

* **[SCREEN / ACTION]:**
  * Switch back to **Tab 1 (Live Cloud Run App)** (or show `backend/internal/gemini/client.go` / `audio.go` briefly if desired, keeping the live app visible).

* **[SPOKEN SCRIPT]:**
  > "Two gnarly engineering challenges took real iteration to get right:
  >
  > **First, defeating American accent drift in TTS.** Out of the box, prebuilt neural voices default toward `en-US` prosody and young announcer energy. We solved this by combining explicit `en-SG` BCP-47 locale conditioning in `speechConfig` with structured **Director’s Notes** (`# AUDIO PROFILE`, `## THE SCENE`, and `### DIRECTOR'S NOTES`) specifying 65-to-75-year-old weathered vocal timbre and syllable-timed Singlish cadence. We built a single-clip test harness first to audition and lock in the accent before batch-generating all 12 voices.
  >
  > **Second, zero-cutoff browser audio streaming.** Gemini outputs raw, headerless **24 kHz, 16-bit little-endian mono PCM** bytes, which browsers cannot play directly and which play at chipmunk speed if misclocked at 48 kHz. In Go, we built a binary `RIFF/WAVE` encoder (`WrapPCMToWAV`) that computes exact byte rates and stream lengths, proxied cleanly from S3/GCS through our Go API to eliminate CORS issues—verified with automated Go unit tests for 12-clip deduplication and headless Chrome Karma tests for the UI."

---

### `[2:45 – 3:00]` Memorable Close *(Built for No-Q&A Format)*

* **[SCREEN / ACTION]:**
  * End on the live **Cloud Run** WhatsApp chat screen showing both voice notes and the family replies.

* **[SPOKEN SCRIPT]:**
  > "Scammers use urgency and familiarity to trick our seniors. With **Gemini Multimodal**, **Gemini Audio**, and **Google Cloud Run**, **ScamShield Family Voice** fights back in the exact medium, language, and trusted elderly voices our families already love. Our code is public on GitHub, our app is live on Cloud Run—thank you!"
