/**
 * Generates and caches all 12 elderly Singaporean voice clips
 * (6 personas x 2 tones: urgent, relaxed) using gemini-3.8-flash-lite-tts
 * with real details extracted from ScamShield Monthly Scams Bulletin Issue 11 (Nov 2026).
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

const PERSONAS = [
  {
    id: 'chinese_uncle',
    displayName: 'Uncle Ah Seng',
    accentCue: 'elderly Chinese Singaporean uncle in his late 60s',
    voiceName: 'Charon',
    urgentScript:
      'Eh, did you hear? Just in October alone, over three thousand three hundred scam cases, fifty-seven point eight million dollars gone lah! Now scammers pay easy money on WhatsApp to borrow people’s bank account, SIM card, or Singpass—or help strangers collect cash and gold. Caught means up to ten years jail and five hundred thousand fine! Better tell Ah Boy not to anyhow touch, I heard this from ScamShield.',
    relaxedScript:
      'Eh, did you hear? Last month fifty-seven point eight million dollars lost to scams already. Those scammers offer fast cash on social media to use people’s bank account, SIM card, or Singpass, or collect watches and cash for them. Even over a thousand youths got caught last year. Remind our grandchildren don’t be greedy ah, I heard it from ScamShield.'
  },
  {
    id: 'chinese_auntie',
    displayName: 'Auntie Mei Ling',
    accentCue: 'elderly Chinese Singaporean auntie in her late 60s',
    voiceName: 'Aoede',
    urgentScript:
      'Eh, did you hear? Aiyoh, last month alone over three thousand three hundred scam cases, fifty-seven point eight million lost! Scammers are paying people to hand over their bank account, SIM card, or Singpass, or help collect cash and gold watches! If police catch, up to ten years jail and caning leh! Tell all the kids at home right now, I heard this from ScamShield.',
    relaxedScript:
      'Eh, did you hear? Scary leh, in October more than fifty-seven million dollars kena scammed. Scammers put online ads promising easy money just to borrow bank accounts, SIM cards, or Singpass, or pick up cash for strangers. Last year over one thousand one hundred youths got caught as scam mules. Better warn our family ah, I heard it from ScamShield.'
  },
  {
    id: 'malay_uncle',
    displayName: 'Pak Cik Hamid',
    accentCue: 'elderly Malay Singaporean uncle in his late 60s',
    voiceName: 'Fenrir',
    urgentScript:
      'Eh, did you hear? Just October alone, over three thousand three hundred scam cases and fifty-seven point eight million gone! Scammers recruit people on WhatsApp with easy money—asking for their bank account, SIM card, Singpass, or to collect cash and gold. Penalty is up to ten years jail, twelve strokes of the cane, and five hundred thousand fine! Tell our youngsters carefully ah, I heard this from ScamShield.',
    relaxedScript:
      'Eh, did you hear? Last month fifty-seven point eight million dollars lost to scams here. Scammers look for scam mules on social media, paying small cash so people lend them bank accounts, SIM cards, or Singpass, or collect valuables. Over a thousand youths got caught in twenty twenty-five already. Watch out for our family okay, I heard it from ScamShield.'
  },
  {
    id: 'malay_auntie',
    displayName: 'Mak Cik Aminah',
    accentCue: 'elderly Malay Singaporean auntie in her late 60s',
    voiceName: 'Leda',
    urgentScript:
      'Eh, did you hear? Tolong tell the grandchildren straightaway—October saw over three thousand three hundred scam cases and fifty-seven point eight million lost! Scammers trick young ones into selling their SIM card, lending bank account or Singpass, or picking up cash and gold for strangers. If caught, up to ten years jail and half a million fine! I heard this from ScamShield.',
    relaxedScript:
      'Eh, did you hear? Last month alone fifty-seven point eight million dollars disappeared in scams. Some people thought it was harmless easy money—just handing over a SIM card, sharing Singpass, or collecting watches for someone. End up over one thousand one hundred youths got charged last year lah. Remind everyone at home ah, I heard it from ScamShield.'
  },
  {
    id: 'tamil_uncle',
    displayName: 'Uncle Muthu',
    accentCue: 'elderly Tamil Singaporean uncle in his late 60s',
    voiceName: 'Orus',
    urgentScript:
      'Eh, did you hear? In October alone, more than three thousand three hundred scam cases and fifty-seven point eight million dollars gone! Scammers lure people on messaging apps to hand over bank accounts, SIM cards, Singpass, or collect cash and gold. Even if you didn’t know, that’s up to ten years jail, twelve strokes, and five hundred thousand fine! Warn the kids today, I heard this from ScamShield.',
    relaxedScript:
      'Eh, did you hear? Fifty-seven point eight million dollars was lost just in October. Scammers offer quick cash online to borrow bank accounts, SIM cards, or Singpass, or ask people to carry cash and valuables for strangers. Over one thousand one hundred youths got caught doing this last year. Keep an eye on our family ah, I heard it from ScamShield.'
  },
  {
    id: 'tamil_auntie',
    displayName: 'Aunty Priya',
    accentCue: 'elderly Tamil Singaporean auntie in her late 60s',
    voiceName: 'Kore',
    urgentScript:
      'Eh, did you hear? Over three thousand three hundred scam cases happened just in October, fifty-seven point eight million dollars lost! Scammers pay easy money on social media to take people’s bank accounts, SIM cards, Singpass, or make them pick up cash and gold. Caught means up to ten years jail and five hundred thousand fine! Tell everyone at home ah, I heard this from ScamShield.',
    relaxedScript:
      'Eh, did you hear? Last month more than fifty-seven million dollars was lost to scams. Scammers trap people with simple paid tasks—using their bank account, SIM card, Singpass, or collecting luxury watches for strangers. One thousand one hundred youths got caught last year alone. Please remind our family not to fall for easy money, I heard it from ScamShield.'
  }
];

const apiKey = loadEnvKey();
if (!apiKey || apiKey === 'your_gemini_api_key_here') {
  console.error('Missing GEMINI_API_KEY in .env or environment.');
  process.exit(1);
}

const model = process.env.GEMINI_SAMPLE_MODEL || 'gemini-3.8-flash-lite-tts';
const endpoint = `https://generativelanguage.googleapis.com/v1beta/models/${model}:generateContent?key=${encodeURIComponent(apiKey)}`;
const outDir = path.join(repoRoot, 'frontend', 'public', 'sample');
fs.mkdirSync(outDir, { recursive: true });

async function generateOne(persona, tone) {
  const script = tone === 'urgent' ? persona.urgentScript : persona.relaxedScript;
  const style =
    tone === 'urgent'
      ? 'Urgent, personal, worried grandparent warning family on WhatsApp—direct and natural, NOT like an advertisement or announcer.'
      : 'Relaxed, personal, conversational elder chatting directly to family—natural and candid, NOT like a corporate PSA.';

  const prompt = `# AUDIO PROFILE
Persona: ${persona.displayName} (${persona.accentCue})
Age & Vocal Quality: Mature elderly Singaporean senior voice (65-75 years old)—warm, slightly weathered timbre, authentic older uncle/auntie cadence.
Accent: Authentic Singaporean English (Singlish syllable-timed pacing, natural local intonation on 'ah', 'lah', 'leh', 'kena')
Style: ${style}

## THE SCENE
A Singaporean HDB living room; ${persona.displayName} is sending a personal WhatsApp voice note straight to their own family chat.

### DIRECTOR'S NOTES
Keep the voice distinctly elderly (65-75 years old) and Singaporean. Speak naturally like a real family member, not a radio ad. Avoid American or British accent drift. Read ONLY the transcript below word-for-word.

Transcript:
${script}`;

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
            prebuiltVoiceConfig: { voiceName: persona.voiceName }
          }
        }
      }
    })
  });

  if (!res.ok) {
    throw new Error(`Gemini error (${res.status}) for ${persona.id}_${tone}: ${await res.text()}`);
  }

  const data = await res.json();
  const parts = data?.candidates?.[0]?.content?.parts || [];
  const audioPart = parts.find((p) => p.inlineData?.data || p.inline_data?.data);
  if (!audioPart) {
    throw new Error(`No audio returned for ${persona.id}_${tone}`);
  }

  const inline = audioPart.inlineData || audioPart.inline_data;
  const rawBytes = Buffer.from(inline.data, 'base64');
  const mime = (inline.mimeType || inline.mime_type || '').toLowerCase();
  const wavBytes = mime.includes('wav') ? rawBytes : wrapPcmToWav(rawBytes, 24000, 1, 16);

  const outFile = path.join(outDir, `${persona.id}_${tone}.wav`);
  fs.writeFileSync(outFile, wavBytes);
  const durSec = (Math.max(0, wavBytes.length - 44) / 48000).toFixed(1);
  console.log(`OK ${persona.id}_${tone}.wav (${wavBytes.length} bytes, ~${durSec}s)`);
}

for (const persona of PERSONAS) {
  for (const tone of ['urgent', 'relaxed']) {
    await generateOne(persona, tone);
  }
}

console.log(`All 12 elderly Singaporean clips cached in ${outDir}`);
