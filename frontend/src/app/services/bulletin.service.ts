import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, catchError, of } from 'rxjs';
import {
  AudioClip,
  Bulletin,
  PERSONA_OPTIONS,
  PaginatedBulletins,
  PersonaId,
  Tone
} from '../models/bulletin.model';

@Injectable({ providedIn: 'root' })
export class BulletinService {
  readonly apiBaseUrl =
    typeof window !== 'undefined' && window.location.port === '4200'
      ? 'http://localhost:8080'
      : '';

  constructor(private readonly http: HttpClient) {}

  getBulletins(page: number, limit = 3): Observable<{ data: PaginatedBulletins; offline: boolean }> {
    const url = `${this.apiBaseUrl}/api/bulletins?page=${page}&limit=${limit}`;
    return new Observable((subscriber) => {
      this.http
        .get<PaginatedBulletins>(url)
        .pipe(catchError(() => of(null)))
        .subscribe((res) => {
          if (res) {
            subscriber.next({ data: res, offline: false });
          } else {
            subscriber.next({ data: this.getOfflinePage(page, limit), offline: true });
          }
          subscriber.complete();
        });
    });
  }

  triggerNewsMaker(): Observable<{ ok: boolean }> {
    return new Observable((subscriber) => {
      this.http
        .post(`${this.apiBaseUrl}/api/newsmaker/run`, {})
        .pipe(catchError(() => of(null)))
        .subscribe((res) => {
          subscriber.next({ ok: res !== null });
          subscriber.complete();
        });
    });
  }

  resolveAudioUrl(clip: AudioClip): string {
    if (clip.audio_url) {
      return `${this.apiBaseUrl}${clip.audio_url}`;
    }
    return `${this.apiBaseUrl}/api/bulletins/${clip.bulletin_id}/audio?persona=${clip.persona}&tone=${clip.tone}`;
  }

  private getOfflinePage(page: number, limit: number): PaginatedBulletins {
    const all = OFFLINE_SAMPLE_BULLETINS;
    const totalPages = Math.max(1, Math.ceil(all.length / limit));
    const safePage = Math.min(Math.max(1, page), totalPages);
    const start = (safePage - 1) * limit;
    return {
      items: all.slice(start, start + limit),
      page: safePage,
      limit,
      total_items: all.length,
      total_pages: totalPages
    };
  }
}

const ISSUE_11_SCRIPTS: Record<string, { script: string; duration: number }> = {
  chinese_uncle_urgent: {
    duration: 21,
    script:
      'Eh, did you hear? Just in October alone, over three thousand three hundred scam cases, fifty-seven point eight million dollars gone lah! Now scammers pay easy money on WhatsApp to borrow people’s bank account, SIM card, or Singpass—or help strangers collect cash and gold. Caught means up to ten years jail and five hundred thousand fine! Better tell Ah Boy not to anyhow touch, I heard this from ScamShield.'
  },
  chinese_uncle_relaxed: {
    duration: 21,
    script:
      'Eh, did you hear? Last month fifty-seven point eight million dollars lost to scams already. Those scammers offer fast cash on social media to use people’s bank account, SIM card, or Singpass, or collect watches and cash for them. Even over a thousand youths got caught last year. Remind our grandchildren don’t be greedy ah, I heard it from ScamShield.'
  },
  chinese_auntie_urgent: {
    duration: 21,
    script:
      'Eh, did you hear? Aiyoh, last month alone over three thousand three hundred scam cases, fifty-seven point eight million lost! Scammers are paying people to hand over their bank account, SIM card, or Singpass, or help collect cash and gold watches! If police catch, up to ten years jail and caning leh! Tell all the kids at home right now, I heard this from ScamShield.'
  },
  chinese_auntie_relaxed: {
    duration: 21,
    script:
      'Eh, did you hear? Scary leh, in October more than fifty-seven million dollars kena scammed. Scammers put online ads promising easy money just to borrow bank accounts, SIM cards, or Singpass, or pick up cash for strangers. Last year over one thousand one hundred youths got caught as scam mules. Better warn our family ah, I heard it from ScamShield.'
  },
  malay_uncle_urgent: {
    duration: 22,
    script:
      'Eh, did you hear? Just October alone, over three thousand three hundred scam cases and fifty-seven point eight million gone! Scammers recruit people on WhatsApp with easy money—asking for their bank account, SIM card, Singpass, or to collect cash and gold. Penalty is up to ten years jail, twelve strokes of the cane, and five hundred thousand fine! Tell our youngsters carefully ah, I heard this from ScamShield.'
  },
  malay_uncle_relaxed: {
    duration: 21,
    script:
      'Eh, did you hear? Last month fifty-seven point eight million dollars lost to scams here. Scammers look for scam mules on social media, paying small cash so people lend them bank accounts, SIM cards, or Singpass, or collect valuables. Over a thousand youths got caught in twenty twenty-five already. Watch out for our family okay, I heard it from ScamShield.'
  },
  malay_auntie_urgent: {
    duration: 21,
    script:
      'Eh, did you hear? Tolong tell the grandchildren straightaway—October saw over three thousand three hundred scam cases and fifty-seven point eight million lost! Scammers trick young ones into selling their SIM card, lending bank account or Singpass, or picking up cash and gold for strangers. If caught, up to ten years jail and half a million fine! I heard this from ScamShield.'
  },
  malay_auntie_relaxed: {
    duration: 21,
    script:
      'Eh, did you hear? Last month alone fifty-seven point eight million dollars disappeared in scams. Some people thought it was harmless easy money—just handing over a SIM card, sharing Singpass, or collecting watches for someone. End up over one thousand one hundred youths got charged last year lah. Remind everyone at home ah, I heard it from ScamShield.'
  },
  tamil_uncle_urgent: {
    duration: 22,
    script:
      'Eh, did you hear? In October alone, more than three thousand three hundred scam cases and fifty-seven point eight million dollars gone! Scammers lure people on messaging apps to hand over bank accounts, SIM cards, Singpass, or collect cash and gold. Even if you didn’t know, that’s up to ten years jail, twelve strokes, and five hundred thousand fine! Warn the kids today, I heard this from ScamShield.'
  },
  tamil_uncle_relaxed: {
    duration: 21,
    script:
      'Eh, did you hear? Fifty-seven point eight million dollars was lost just in October. Scammers offer quick cash online to borrow bank accounts, SIM cards, or Singpass, or ask people to carry cash and valuables for strangers. Over one thousand one hundred youths got caught doing this last year. Keep an eye on our family ah, I heard it from ScamShield.'
  },
  tamil_auntie_urgent: {
    duration: 21,
    script:
      'Eh, did you hear? Over three thousand three hundred scam cases happened just in October, fifty-seven point eight million dollars lost! Scammers pay easy money on social media to take people’s bank accounts, SIM cards, Singpass, or make them pick up cash and gold. Caught means up to ten years jail and five hundred thousand fine! Tell everyone at home ah, I heard this from ScamShield.'
  },
  tamil_auntie_relaxed: {
    duration: 21,
    script:
      'Eh, did you hear? Last month more than fifty-seven million dollars was lost to scams. Scammers trap people with simple paid tasks—using their bank account, SIM card, Singpass, or collecting luxury watches for strangers. One thousand one hundred youths got caught last year alone. Please remind our family not to fall for easy money, I heard it from ScamShield.'
  }
};

function buildIssue11Clips(): AudioClip[] {
  const clips: AudioClip[] = [];
  let idCounter = 100;
  for (const p of PERSONA_OPTIONS) {
    for (const tone of ['urgent', 'relaxed'] as Tone[]) {
      idCounter++;
      const entry = ISSUE_11_SCRIPTS[`${p.id}_${tone}`];
      clips.push({
        id: idCounter,
        bulletin_id: 1,
        persona: p.id as PersonaId,
        tone,
        script: entry.script,
        object_key: `offline/1/${p.id}_${tone}.wav`,
        mime_type: 'audio/wav',
        audio_source: 'gemini-3.8-flash-lite-tts',
        duration_sec: entry.duration
      });
    }
  }
  return clips;
}

function buildSampleClips(bulletinId: number, title: string, advice: string): AudioClip[] {
  const clips: AudioClip[] = [];
  let idCounter = bulletinId * 100;
  for (const p of PERSONA_OPTIONS) {
    for (const tone of ['urgent', 'relaxed'] as Tone[]) {
      idCounter++;
      const prefix =
        tone === 'urgent'
          ? `Eh, did you hear? Careful ah! Got scammers using ${title} to cheat people.`
          : `Eh, did you hear? Watch out for ${title} going around lately.`;
      clips.push({
        id: idCounter,
        bulletin_id: bulletinId,
        persona: p.id as PersonaId,
        tone,
        script: `${prefix} ${advice} Tell everyone at home ah, I heard this from ScamShield.`,
        object_key: `offline/${bulletinId}/${p.id}_${tone}.wav`,
        mime_type: 'audio/wav',
        audio_source: 'offline-preview',
        duration_sec: tone === 'urgent' ? 15.0 : 15.5
      });
    }
  }
  return clips;
}

const OFFLINE_SAMPLE_BULLETINS: Bulletin[] = [
  {
    id: 1,
    source_guid: 'urn:isomer:resource:443077',
    title: 'Monthly Scams Bulletin Issue 11 - Scam Mules & Easy Money Traps',
    scam_type: 'Scam Mule Alert',
    summary:
      'Over 3,300 scam cases and S$57.8M lost in October 2026. Scammers pay "easy money" on WhatsApp & social media to borrow bank accounts, SIM cards, Singpass, or collect cash & gold—carrying penalties up to S$500,000 fine, 10 years jail, and 12 strokes of the cane.',
    safety_tips: [
      'Never sell or lend your bank/PayNow accounts, SIM cards, or Singpass.',
      'Never collect cash, gold, or luxury watches for strangers.',
      'Warn youths and family members—1,114 youths were caught in 2025.'
    ],
    source_url: 'https://www.scamshield.gov.sg/resources/scam-bulletins/',
    poster_url:
      'https://isomer-user-content.by.gov.sg/537/91265550-4ac3-43cd-b097-53d94a3c72a6/Monthly%20Scams%20Bulletin%202026%20Issue%2011%20(November).pdf',
    published_at: '2026-11-20T00:00:00Z',
    audio_clips: buildIssue11Clips()
  },
  {
    id: 2,
    source_guid: 'urn:isomer:resource:437897',
    title: 'Monthly Scams Bulletin Issue 10 - Fake Digital Card Task Scams',
    scam_type: 'Job Scam',
    summary:
      'Victims receive messages offering fake jobs requiring them to open digital trading card packs for commissions, then lose savings when asked to top up funds.',
    safety_tips: [
      'Be skeptical of high-paying work-from-home tasks.',
      'Do not share Singpass or banking credentials on unfamiliar sites.',
      'Never transfer your own money to unlock job commissions.'
    ],
    source_url: 'https://www.scamshield.gov.sg/resources/scam-bulletins/',
    poster_url:
      'https://isomer-user-content.by.gov.sg/537/b09c35ef-c1b8-40fd-9946-d4f8f0cfa6ef/Monthly%20Scams%20Bulletin%202026%20Issue%2010%20(October).pdf',
    published_at: '2026-10-16T00:00:00Z',
    audio_clips: buildSampleClips(
      2,
      'fake digital card job tasks',
      'No real job asks you to keep topping up your own savings first.'
    )
  },
  {
    id: 3,
    source_guid: 'urn:isomer:resource:420589',
    title: 'Monthly Scams Bulletin Issue 09 - E-Commerce Scams Alert',
    scam_type: 'E-Commerce Scam',
    summary:
      '3,865 e-commerce scam cases with S$8.3 million lost in H1 2026. Scammers lure buyers off official platforms and send fake PayNow screenshots or phishing links.',
    safety_tips: [
      'Always keep payments inside official platform escrow.',
      'Verify actual bank balance instead of trusting screenshots.',
      'Never enter bank OTPs on links sent by buyers or sellers.'
    ],
    source_url: 'https://www.scamshield.gov.sg/resources/scam-bulletins/',
    poster_url:
      'https://isomer-user-content.by.gov.sg/537/5a79245c-7045-45a1-be7e-033f63ca977d/Monthly%20Scams%20Bulletin%202026%20Issue%209%20(September).pdf',
    published_at: '2026-09-18T00:00:00Z',
    audio_clips: buildSampleClips(
      3,
      'Carousell and online shopping scams',
      'Three thousand eight hundred cases already—always pay inside the official app only!'
    )
  },
  {
    id: 4,
    source_guid: 'urn:isomer:resource:392800',
    title: 'Monthly Scams Bulletin Issue 08 - Lucky Draw Fee Scams',
    scam_type: 'Lucky Draw Scam',
    summary:
      'If you are ever asked to pay a processing fee or tax to claim lucky draw winnings, it is a scam.',
    safety_tips: [
      'Legitimate lucky draws never ask winners to pay fees first.',
      'Check directly with the official company website.',
      'Block and report suspicious WhatsApp accounts.'
    ],
    source_url: 'https://www.scamshield.gov.sg/resources/scam-bulletins/',
    poster_url:
      'https://isomer-user-content.by.gov.sg/537/0577deee-005b-4f9a-9f81-d17e79d833a3/Monthly%20Scams%20Bulletin%202026%20Issue%208%20(August).pdf',
    published_at: '2026-08-14T00:00:00Z',
    audio_clips: buildSampleClips(
      4,
      'lucky draw prize scams',
      'If they ask you to pay a fee just to collect winnings, confirm scam one!'
    )
  }
];
