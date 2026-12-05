# ScamShield Family Voice — 3-Minute Pitch & Demo Script

> **Live Cloud Run URL:** https://scamshield-family-chat-896896264093.asia-southeast1.run.app  
> **Format Target:** Works identically for **Prelims Video Submission** (≤ 3:00 min) and **Finals Stage Pitch** (3:00 min strict, **no Q&A**).

---

## 1. Prize & Judging Alignment Matrix

| Category / Criterion | How Our Story & Demo Explicitly Hit It | Phase / Timestamp |
| :--- | :--- | :--- |
| **Track: Builder (Technical Developers)** *(or Novice)* — **\$1,500 / \$1,000** | Full-stack Go `NewsMaker` 23h cron scraper + Angular 19 Flexbox app + PostgreSQL + S3/GCS + unified multi-stage Docker container running live on **Google Cloud Run**. | Phases 2 & 3 (`0:35 – 2:35`) |
| **Special Award 05: Best Use of Gemini Audio (\$500)** | **`gemini-3.8-flash-lite-tts`** with `en-SG` conditioning + elderly 65–75 Director's Notes synthesizes **12 distinct Singaporean senior voices** (6 personas × **Urgent** & **Relaxed** moods) starting with *"Eh, did you hear?"*. | Phase 2 (`0:35 – 1:50`) |
| **Special Award 07: Best Use of Gemini 4 (\$500)** | End-to-end multimodal pipeline & agentic prompt engineering built with **Gemini 4**, turning dense government PDFs into candid, non-corporate Singlish voice notes. | Phase 3 (`1:50 – 2:35`) |
| **Special Award 06: Best Use of Managed Agents (\$500)** | Autonomous **`NewsMaker` scheduled agent** (23h cron / Cloud Scheduler) scraping ScamShield bulletins, digesting posters via **`gemini-3.5-flash-lite`**, and pre-caching 12 voice variations. | Phase 3 (`1:50 – 2:35`) |
| **Judge Pillar 1: Wow Factor** | **Zero-install reach + flipping viral WhatsApp chain messages:** turning elderly forwarding habits from a scam vulnerability into a trusted peer-to-peer shield—complete with real Singlish senior voices and 3-second `...` family replies. | Phase 1 & 2 (`0:00 – 1:15`) |
| **Judge Pillar 2: Execution** | Complete working flow on the **live Cloud Run deployment**—visual pagination, persona & mood (`Urgent` vs `Relaxed`) selection on Issue 11, live audio playback, transcript toggle, and official ScamShield PDF link. | Phase 2 (`0:35 – 1:50`) |
| **Judge Pillar 3: Use of Gemini & Google Services** | **`gemini-3.5-flash-lite`** (multimodal PDF poster digestion) + **`gemini-3.8-flash-lite-tts`** (12 elderly `en-SG` voices) + **Google Cloud Run**, **Cloud Scheduler**, **Cloud SQL**, **Cloud Storage**, and **Secret Manager**. | Phase 3 (`1:50 – 2:20`) |
| **Judge Pillar 4: Technical Merit** | Defeating `en-US` accent drift via `languageCode: "en-SG"` + `# AUDIO PROFILE / DIRECTOR'S NOTES`, and encoding headerless 24 kHz 16-bit raw PCM bytes into `RIFF/WAVE` streams in Go—verified with automated Go & Chrome Headless tests. | Phase 3 (`2:20 – 2:45`) |

---

## 2. Three-Phase Script (~2:40 Runtime)

### Phase 1: Problem Statement & Core Insight `[0:00 – 0:35]`
*(Zero-Install WhatsApp Reach & Flipping Viral Chain Messages)*

* **[VISUAL]:** Problem Statement slide — S\$57.8M lost across 3,300+ scam cases in October 2026; contrast between unread web PDFs / app-install friction vs. forwarded WhatsApp voice notes among seniors.
* **[NARRATION]:**
  > "In October alone, Singaporeans lost **57.8 million dollars** across over **3,300 scam cases**. ScamShield publishes great monthly PDF posters, and there are plenty of anti-scam apps—but asking 70-year-old seniors to install a new app or read a government webpage hits massive friction.
  >
  > Meanwhile, almost every elderly parent in Singapore already uses **WhatsApp** every morning—and they love forwarding voice messages. Scammers exploit viral chain messages to spread panic. **ScamShield Family Voice** flips that habit on its head: turning official ScamShield posters into authentic, forwardable **elderly Singaporean voice notes** so trusted scam warnings spread person-to-person, improving the reliability ratio of family chain messages."

---

### Phase 2: Demonstration of Features on Live Cloud Run `[0:35 – 1:50]`
*(Web Sender Portal + Simulated Elderly WhatsApp Group + Urgent & Relaxed Moods)*

* **[VISUAL]:** Live browser recording of https://scamshield-family-chat-896896264093.asia-southeast1.run.app:
  1. Show the split-screen layout: explain that the **left pane** (`ScamShield Voice Studio`) is the caregiver/community sender web portal (placed side-by-side for the demo), while the **right pane** is the senior’s existing WhatsApp group chat.
  2. Click **Next** and **Prev** on the pagination controls to browse official ScamShield bulletins, then select **Issue 11 — Scam Mules & Easy Money Traps**.
  3. Select **Chinese Uncle (`Uncle Ah Seng`)** + **Urgent** mood → click **Send Voice Note to Family Chat →** → click **▶ Play**.
  4. Let Uncle Ah Seng’s generated `.wav` play (*"Eh, did you hear? Just in October alone..."* through *"...I heard this from ScamShield."*) while **Ah Ma** and **Ah Gong** show `...` typing bubbles and automatically reply within 3 seconds!
  5. Switch to **Malay Auntie (`Mak Cik Aminah`)** + **Relaxed** mood → click **Send Voice Note to Family Chat →** → click **▶ Play** so judges hear the warm, conversational kopi-chat contrast, plus the readable transcript and **Heard from Official ScamShield SG** link card at the bottom.

* **[NARRATION — Part 2A (Before Clip 1)]:**
  > "Here is our live app running on **Google Cloud Run**. For this demo, the left side shows the web portal where community volunteers or caregivers prepare and send alerts—though in production it lives as its own standalone webpage, while seniors simply receive and forward voice notes inside WhatsApp. We can paginate through official bulletins, pick from **six Singaporean Uncle and Auntie personas**, and choose between **Urgent** and **Relaxed** moods to suit different listeners. Let’s send November’s Scam Mule alert as **Uncle Ah Seng** in an **Urgent** mood:"
* **[AUDIO PLAYBACK — Clip 1 (`chinese_uncle_urgent.wav`, 26s)]:**
  > *"Eh, did you hear? Just in October alone, over three thousand three hundred scam cases, fifty-seven point eight million dollars gone lah! Now scammers pay easy money on WhatsApp to borrow people’s bank account, SIM card, or Singpass—or help strangers collect cash and gold. Caught means up to ten years jail and five hundred thousand fine! Better tell Ah Boy not to anyhow touch, I heard this from ScamShield."*
* **[NARRATION — Part 2B (Between Clips)]:**
  > "Within three seconds, elderly relatives respond naturally in chat—and notice how the message shares concrete PDF details first before ending with *'I heard this from ScamShield'* alongside the verified source link. Some seniors tune out alarmist warnings, so every persona also has a **Relaxed** mood—listen to **Mak Cik Aminah**:"
* **[AUDIO PLAYBACK — Clip 2 (`malay_auntie_relaxed.wav`, 24s)]:**
  > *"Eh, did you hear? Last month alone fifty-seven point eight million dollars disappeared in scams. Some people thought it was harmless easy money—just handing over a SIM card, sharing Singpass, or collecting watches for someone. End up over one thousand one hundred youths got charged last year lah. Remind everyone at home ah, I heard it from ScamShield."*

---

### Phase 3: Architecture & Technical Merit `[1:50 – 2:45]`
*(Gemini Multimodal + Gemini 3.8 TTS + Go PCM Encoder + Cloud Run)*

* **[VISUAL]:** Animated System Architecture diagram highlighting each stage in sequence:
  1. `ScamShield RSS & PDF Posters` → Go `NewsMaker` 23h Cron (`Cloud Scheduler`).
  2. **`gemini-3.5-flash-lite`** Multimodal PDF Digestion → Summary + 12 personal Singlish scripts.
  3. **`gemini-3.8-flash-lite-tts`** (`languageCode: "en-SG"` + 65–75 yr old `# AUDIO PROFILE / DIRECTOR'S NOTES`) → Go 24 kHz 16-bit PCM-to-`RIFF/WAVE` encoder.
  4. `Cloud SQL (PostgreSQL)` + `Cloud Storage (S3 Interop)` + `Secret Manager` + unified Go/Angular container on **Google Cloud Run**.

* **[NARRATION]:**
  > "Under the hood, our Go **`NewsMaker`** service runs on a **23-hour schedule** via **Cloud Scheduler**, scraping ScamShield’s RSS feed and downloading raw multi-page PDF posters.
  >
  > First, **Gemini Multimodal (`gemini-3.5-flash-lite`)** digests each visual PDF poster directly—extracting real loss figures, scam mule tactics, and legal penalties into twelve personal Singlish scripts with zero corporate ad-speak.
  >
  > Second, **Gemini Audio (`gemini-3.8-flash-lite-tts`)** synthesizes all twelve voices. Out of the box, neural TTS voices drift toward young American prosody—so we engineered explicit `en-SG` locale conditioning paired with structured **Director’s Notes** specifying weathered 65-to-75-year-old vocal timbre and syllable-timed Singlish cadence, auditioning a single voice clip first before batch-caching all twelve.
  >
  > Finally, because Gemini returns headerless **24 kilohertz 16-bit raw PCM** bytes, our Go backend wraps every stream in a binary `RIFF/WAVE` header, stores audio in **S3-compatible Cloud Storage** and metadata in **PostgreSQL**, and serves both the Go API and Angular UI from one container on **Google Cloud Run**—verified by automated Go and headless Chrome unit tests.
  >
  > Zero new apps for seniors—just trusted voices worth forwarding. Thank you!"
