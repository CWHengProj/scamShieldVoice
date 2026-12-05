/**
 * Generates ONE sample Singaporean voice clip (Chinese Singaporean Uncle, Urgent)
 * into frontend/public/sample/chinese_uncle_urgent.wav so the user can test
 * Gemini's Singaporean accent quality before generating all 12 clips per bulletin.
 *
 * Usage:
 *   node scripts/generate-one-sample.mjs
 * Reads GEMINI_API_KEY from environment or .env in repo root.
 */

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');

function loadEnvKey() {
  if (process.env.GEMINI_API_KEY) {
    return process.env.GEMINI_API_KEY.trim();
  }
  const envPath = path.join(repoRoot, '.env');
  if (!fs.existsSync(envPath)) {
    return '';
  }
  const lines = fs.readFileSync(envPath, 'utf8').split(/\r?\n/);
  for (const line of lines) {
    const m = line.match(/^\s*GEMINI_API_KEY\s*=\s*(.+?)\s*$/);
    if (m) {
      return m[1].replace(/^['"]|['"]$/g, '').trim();
    }
  }
  return '';
}

function wrapPcmToWav(pcmBuffer, sampleRate = 24000, channels = 1, bitsPerSample = 16) {
  const byteRate = sampleRate * channels * (bitsPerSample / 8);
  const blockAlign = channels * (bitsPerSample / 8);
  const dataSize = pcmBuffer.length;
  const header = Buffer.alloc(44);

  header.write('RIFF', 0);
  header.writeUInt32LE(36 + dataSize, 4);
  header.write('WAVE', 8);
  header.write('fmt ', 12);
  header.writeUInt32LE(16, 16);
  header.writeUInt16LE(1, 20);
  header.writeUInt16LE(channels, 22);
  header.writeUInt32LE(sampleRate, 24);
  header.writeUInt32LE(byteRate, 28);
  header.writeUInt16LE(blockAlign, 32);
  header.writeUInt16LE(bitsPerSample, 34);
  header.write('data', 36);
  header.writeUInt32LE(dataSize, 40);

  return Buffer.concat([header, pcmBuffer]);
}

const apiKey = loadEnvKey();
if (!apiKey || apiKey === 'your_gemini_api_key_here') {
  console.error('Missing GEMINI_API_KEY. Add it to .env or set $env:GEMINI_API_KEY and re-run.');
  process.exit(1);
}

const model = process.env.GEMINI_SAMPLE_MODEL || 'gemini-3.8-flash-lite-tts';
const script =
  'Eh, did you hear? Careful ah! ScamShield just warned about fake job offers on WhatsApp and Telegram. ' +
  'They ask you to pay money first to get commission, confirm scam one lah! Never transfer money, call 1799 to check okay!';

const prompt = `# AUDIO PROFILE
Persona: Uncle Ah Seng (Chinese Singaporean uncle in his 60s)
Accent: Authentic Singaporean English (Singlish syllable-timed cadence, natural local intonation on 'ah', 'lah', 'okay')
Style: Urgent, concerned, caring family warning—clear and easy for elderly relatives to understand.

## THE SCENE
A Singaporean HDB living room; Uncle Ah Seng is recording a quick WhatsApp voice note to warn his family group right after seeing an official ScamShield bulletin.

### DIRECTOR'S NOTES
Avoid American or British accent drift. Keep consonants crisp for elderly listeners and read ONLY the transcript below word-for-word.

Transcript:
${script}`;

const endpoint = `https://generativelanguage.googleapis.com/v1beta/models/${model}:generateContent?key=${encodeURIComponent(apiKey)}`;

const res = await fetch(endpoint, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    contents: [{ parts: [{ text: prompt }] }],
    generationConfig: {
      responseModalities: ['AUDIO'],
      speechConfig: {
        languageCode: 'en-SG',
        voiceConfig: {
          prebuiltVoiceConfig: { voiceName: 'Charon' }
        }
      }
    }
  })
});

if (!res.ok) {
  console.error(`Gemini API error (${res.status}):`, await res.text());
  process.exit(1);
}

const data = await res.json();
const parts = data?.candidates?.[0]?.content?.parts || [];
const audioPart = parts.find((p) => p.inlineData?.data || p.inline_data?.data);
if (!audioPart) {
  console.error('No inline audio found in Gemini response:', JSON.stringify(data, null, 2));
  process.exit(1);
}

const inline = audioPart.inlineData || audioPart.inline_data;
const rawBytes = Buffer.from(inline.data, 'base64');
const mime = (inline.mimeType || inline.mime_type || '').toLowerCase();
const wavBytes = mime.includes('wav') ? rawBytes : wrapPcmToWav(rawBytes, 24000, 1, 16);

const outDir = path.join(repoRoot, 'frontend', 'public', 'sample');
fs.mkdirSync(outDir, { recursive: true });
const outFile = path.join(outDir, 'chinese_uncle_urgent.wav');
fs.writeFileSync(outFile, wavBytes);

console.log(`Generated test clip: ${outFile} (${wavBytes.length} bytes, model=${model})`);
