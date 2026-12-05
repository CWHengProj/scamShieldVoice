import { CommonModule } from '@angular/common';
import { Component, ElementRef, OnDestroy, OnInit, ViewChild } from '@angular/core';
import {
  AudioClip,
  Bulletin,
  ChatMessage,
  PERSONA_OPTIONS,
  PersonaId,
  PersonaOption,
  Tone
} from './models/bulletin.model';
import { BulletinService } from './services/bulletin.service';

interface ElderlyResponder {
  name: string;
  color: string;
  replies: string[];
}

const ELDERLY_RESPONDERS: ElderlyResponder[] = [
  {
    name: 'Ah Ma',
    color: '#c2185b',
    replies: [
      'Oh I see! Good thing this is from ScamShield, very clear.',
      'Oh I see! Thank you for sending the voice message, I understand better now.'
    ]
  },
  {
    name: 'Ah Gong',
    color: '#1565c0',
    replies: [
      'Okay I will take note. Next time I check with you all first before clicking anything.',
      'Okay I will take note. Knowing it comes from government ScamShield makes me feel safer.'
    ]
  },
  {
    name: 'Auntie Linda',
    color: '#6a1b9a',
    replies: [
      'Oh I see! Let me also remind our kopi kaki group about this.',
      'Okay I will take note! Remember 1799 is the ScamShield helpline.'
    ]
  }
];

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './app.component.html',
  styleUrl: './app.component.scss'
})
export class AppComponent implements OnInit, OnDestroy {
  @ViewChild('chatScroll') chatScrollRef?: ElementRef<HTMLDivElement>;

  readonly personas = PERSONA_OPTIONS;
  readonly tones: { id: Tone; label: string }[] = [
    { id: 'urgent', label: 'Urgent' },
    { id: 'relaxed', label: 'Relaxed' }
  ];
  readonly waveformBars = [
    28, 48, 72, 42, 85, 62, 34, 78, 92, 54, 40, 82, 68, 36, 74, 88, 52, 44, 70, 58, 32, 64, 46, 30
  ];

  bulletins: Bulletin[] = [];
  selectedBulletin: Bulletin | null = null;
  selectedPersona: PersonaOption = PERSONA_OPTIONS[0];
  selectedTone: Tone = 'urgent';

  currentPage = 1;
  totalPages = 1;
  totalItems = 0;
  readonly pageSize = 3;

  isLoading = false;
  isRefreshing = false;
  offlineMode = false;

  /** Controls which pane is shown on narrow mobile viewports (< 768px). */
  mobileActivePane: 'selector' | 'chat' = 'selector';

  /** Active simulated typing indicator inside the chat stream ("..." bubble). */
  typingMember: { name: string; color: string } | null = null;

  messages: ChatMessage[] = [];

  private activeAudio: HTMLAudioElement | null = null;
  private activePlayingMsgId: string | null = null;
  private currentUtterance: SpeechSynthesisUtterance | null = null;
  private speakStartTimer: ReturnType<typeof setTimeout> | null = null;
  private fallbackTimer: ReturnType<typeof setInterval> | null = null;
  private replyTimeouts: ReturnType<typeof setTimeout>[] = [];
  private replyCursor = 0;

  constructor(private readonly bulletinService: BulletinService) {}

  ngOnInit(): void {
    this.seedInitialChat();
    this.loadPage(1);
  }

  ngOnDestroy(): void {
    this.stopCurrentPlayback();
    this.clearReplyTimers();
  }

  loadPage(page: number): void {
    this.isLoading = true;
    this.bulletinService.getBulletins(page, this.pageSize).subscribe(({ data, offline }) => {
      this.isLoading = false;
      this.offlineMode = offline;
      this.bulletins = data.items;
      this.currentPage = data.page;
      this.totalPages = data.total_pages;
      this.totalItems = data.total_items;

      if (this.bulletins.length > 0) {
        const stillExists = this.bulletins.find((b) => b.id === this.selectedBulletin?.id);
        this.selectedBulletin = stillExists ?? this.bulletins[0];
      } else {
        this.selectedBulletin = null;
      }
    });
  }

  prevPage(): void {
    if (this.currentPage > 1) {
      this.loadPage(this.currentPage - 1);
    }
  }

  nextPage(): void {
    if (this.currentPage < this.totalPages) {
      this.loadPage(this.currentPage + 1);
    }
  }

  refreshBulletins(): void {
    if (this.isRefreshing) {
      return;
    }
    this.isRefreshing = true;
    this.bulletinService.triggerNewsMaker().subscribe(() => {
      this.isRefreshing = false;
      this.loadPage(1);
    });
  }

  selectBulletin(bulletin: Bulletin): void {
    this.selectedBulletin = bulletin;
  }

  selectPersona(persona: PersonaOption): void {
    this.selectedPersona = persona;
  }

  selectTone(tone: Tone): void {
    this.selectedTone = tone;
  }

  openMobilePane(pane: 'selector' | 'chat'): void {
    this.mobileActivePane = pane;
  }

  sendSelectedBulletinToChat(): void {
    if (!this.selectedBulletin) {
      return;
    }
    const bulletin = this.selectedBulletin;
    const persona = this.selectedPersona;
    const tone = this.selectedTone;
    const clip = this.findClip(bulletin, persona.id, tone);

    const msg: ChatMessage = {
      id: `voice-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
      senderName: 'You',
      senderRole: 'self',
      senderColor: '#075e54',
      timestamp: this.formatNow(),
      bulletin,
      persona,
      tone,
      clip,
      showTranscript: true,
      isPlaying: false,
      progressPct: 0
    };

    this.messages = [...this.messages, msg];
    this.mobileActivePane = 'chat';
    this.scrollToBottom();
    this.scheduleAutomaticElderlyReplies(bulletin.scam_type);
  }

  toggleTranscript(msg: ChatMessage): void {
    msg.showTranscript = !msg.showTranscript;
  }

  togglePlay(msg: ChatMessage): void {
    if (!msg.clip) {
      return;
    }

    if (this.activePlayingMsgId === msg.id && msg.isPlaying) {
      this.stopCurrentPlayback();
      return;
    }

    this.stopCurrentPlayback();
    msg.isPlaying = true;
    msg.progressPct = 0;
    this.activePlayingMsgId = msg.id;

    // Check backend audio endpoint first, or local sample WAV in /sample/ when in preview mode.
    const url = this.offlineMode
      ? `/sample/${msg.clip.persona}_${msg.clip.tone}.wav`
      : this.bulletinService.resolveAudioUrl(msg.clip);

    const audio = new Audio(url);
    this.activeAudio = audio;
    let fellBack = false;

    const triggerFallback = () => {
      if (fellBack || this.activePlayingMsgId !== msg.id) {
        return;
      }
      fellBack = true;
      this.activeAudio = null;
      this.playOfflinePreview(msg);
    };

    audio.addEventListener('timeupdate', () => {
      if (audio.duration && Number.isFinite(audio.duration)) {
        msg.progressPct = Math.min(100, Math.round((audio.currentTime / audio.duration) * 100));
      }
    });

    audio.addEventListener('ended', () => {
      msg.isPlaying = false;
      msg.progressPct = 0;
      this.activePlayingMsgId = null;
      this.activeAudio = null;
    });

    audio.addEventListener('error', triggerFallback);

    audio.play().catch(triggerFallback);
  }

  formatDuration(seconds?: number): string {
    const total = Math.max(1, Math.round(seconds ?? 8));
    const mins = Math.floor(total / 60);
    const secs = total % 60;
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  }

  isBarFilled(msg: ChatMessage, barIndex: number): boolean {
    const pct = ((barIndex + 1) / this.waveformBars.length) * 100;
    return (msg.progressPct ?? 0) >= pct;
  }

  private findClip(bulletin: Bulletin, persona: PersonaId, tone: Tone): AudioClip | undefined {
    return bulletin.audio_clips?.find((c) => c.persona === persona && c.tone === tone);
  }

  private playOfflinePreview(msg: ChatMessage): void {
    const script = msg.clip?.script ?? '';
    const canSpeak = typeof window !== 'undefined' && 'speechSynthesis' in window && !!script;
    const durationMs = Math.max(4000, (msg.clip?.duration_sec ?? 10) * 1000);
    const started = Date.now();

    if (this.fallbackTimer) {
      clearInterval(this.fallbackTimer);
      this.fallbackTimer = null;
    }
    if (this.speakStartTimer) {
      clearTimeout(this.speakStartTimer);
      this.speakStartTimer = null;
    }

    msg.isPlaying = true;
    msg.progressPct = 0;

    if (canSpeak) {
      try {
        window.speechSynthesis.cancel();
        const utter = new SpeechSynthesisUtterance(script);
        this.currentUtterance = utter;

        const preferredVoice = this.pickPreviewVoice(msg.persona?.id);
        if (preferredVoice) {
          utter.voice = preferredVoice;
          utter.lang = preferredVoice.lang;
        } else {
          utter.lang = 'en-SG';
        }
        const isFemale = msg.persona?.id.endsWith('auntie') ?? false;
        utter.pitch = isFemale ? 1.12 : 0.88;
        utter.rate = msg.tone === 'urgent' ? 1.06 : 0.94;

        let speechStarted = false;
        utter.onstart = () => {
          speechStarted = true;
        };
        utter.onend = () => {
          if (this.activePlayingMsgId === msg.id) {
            this.stopCurrentPlayback();
          }
        };
        utter.onerror = () => {
          if (this.activePlayingMsgId === msg.id) {
            this.stopCurrentPlayback();
          }
        };

        // Brief delay avoids Chrome's cancel()+speak() race bug.
        this.speakStartTimer = setTimeout(() => {
          if (this.activePlayingMsgId === msg.id) {
            window.speechSynthesis.speak(utter);
          }
        }, 60);

        this.fallbackTimer = setInterval(() => {
          const elapsed = Date.now() - started;
          msg.progressPct = Math.min(95, Math.round((elapsed / durationMs) * 95));
          if (speechStarted && !window.speechSynthesis.speaking && !window.speechSynthesis.pending) {
            this.stopCurrentPlayback();
          }
        }, 150);
        return;
      } catch {
        // Fall through to timer-only preview if speechSynthesis throws.
      }
    }

    this.fallbackTimer = setInterval(() => {
      const elapsed = Date.now() - started;
      msg.progressPct = Math.min(100, Math.round((elapsed / durationMs) * 100));
      if (elapsed >= durationMs) {
        this.stopCurrentPlayback();
      }
    }, 150);
  }

  private pickPreviewVoice(personaId?: PersonaId): SpeechSynthesisVoice | undefined {
    if (typeof window === 'undefined' || !('speechSynthesis' in window)) {
      return undefined;
    }
    const voices = window.speechSynthesis.getVoices();
    if (!voices.length) {
      return undefined;
    }
    const isFemale = personaId?.endsWith('auntie') ?? false;
    const sgVoice = voices.find((v) => v.lang.toLowerCase().includes('sg'));
    if (sgVoice) {
      return sgVoice;
    }
    const regional = voices.filter((v) =>
      ['en-gb', 'en-my', 'en-in', 'en-au', 'en-us'].some((l) => v.lang.toLowerCase().startsWith(l))
    );
    const pool = regional.length ? regional : voices;
    return (
      pool.find((v) =>
        isFemale
          ? /female|zira|hazel|samantha|libby|sonia|natasha/i.test(v.name)
          : /male|david|george|ryan|daniel|rishi|mark/i.test(v.name)
      ) ?? pool[0]
    );
  }

  private stopCurrentPlayback(): void {
    if (this.activeAudio) {
      this.activeAudio.pause();
      this.activeAudio = null;
    }
    if (this.speakStartTimer) {
      clearTimeout(this.speakStartTimer);
      this.speakStartTimer = null;
    }
    if (this.fallbackTimer) {
      clearInterval(this.fallbackTimer);
      this.fallbackTimer = null;
    }
    this.currentUtterance = null;
    if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
      try {
        window.speechSynthesis.cancel();
      } catch {
        // Ignore browser speech synthesis cleanup errors.
      }
    }
    for (const m of this.messages) {
      m.isPlaying = false;
      m.progressPct = 0;
    }
    this.activePlayingMsgId = null;
  }

  private scheduleAutomaticElderlyReplies(scamType: string): void {
    this.clearReplyTimers();

    // Randomly simulate 1 or 2 family members replying within 3 seconds with a "..." typing bubble.
    const replyCount = (this.replyCursor % 2) + 1;
    const first = ELDERLY_RESPONDERS[this.replyCursor % ELDERLY_RESPONDERS.length];
    const firstText = first.replies[this.replyCursor % first.replies.length];
    this.replyCursor++;

    const t1Start = setTimeout(() => {
      this.typingMember = { name: first.name, color: first.color };
      this.scrollToBottom();
    }, 250);

    const t1Send = setTimeout(() => {
      this.typingMember = null;
      this.messages = [
        ...this.messages,
        {
          id: `elderly-auto-${Date.now()}-1`,
          senderName: first.name,
          senderRole: 'elderly',
          senderColor: first.color,
          timestamp: this.formatNow(),
          text: firstText
        }
      ];
      this.scrollToBottom();
    }, 1500);

    this.replyTimeouts.push(t1Start, t1Send);

    if (replyCount === 2) {
      const second = ELDERLY_RESPONDERS[this.replyCursor % ELDERLY_RESPONDERS.length];
      const secondText = second.replies[this.replyCursor % second.replies.length];
      this.replyCursor++;

      const t2Start = setTimeout(() => {
        this.typingMember = { name: second.name, color: second.color };
        this.scrollToBottom();
      }, 1750);

      const t2Send = setTimeout(() => {
        this.typingMember = null;
        this.messages = [
          ...this.messages,
          {
            id: `elderly-auto-${Date.now()}-2`,
            senderName: second.name,
            senderRole: 'elderly',
            senderColor: second.color,
            timestamp: this.formatNow(),
            text: secondText
          }
        ];
        this.scrollToBottom();
      }, 3000);

      this.replyTimeouts.push(t2Start, t2Send);
    }
  }

  private clearReplyTimers(): void {
    for (const t of this.replyTimeouts) {
      clearTimeout(t);
    }
    this.replyTimeouts = [];
    this.typingMember = null;
  }

  private seedInitialChat(): void {
    this.messages = [
      {
        id: 'sys-1',
        senderName: 'System',
        senderRole: 'system',
        senderColor: '#54656f',
        timestamp: 'Today',
        text: 'Messages in this family group share verified ScamShield Singapore advisories.'
      },
      {
        id: 'elderly-init-1',
        senderName: 'Ah Ma',
        senderRole: 'elderly',
        senderColor: '#c2185b',
        timestamp: '10:30 AM',
        text: 'Morning everyone! Nowadays got so many scam calls, Ah Gong and I don’t know which messages are real.'
      }
    ];
  }

  private scrollToBottom(): void {
    setTimeout(() => {
      const el = this.chatScrollRef?.nativeElement;
      if (el) {
        el.scrollTop = el.scrollHeight;
      }
    }, 40);
  }

  private formatNow(): string {
    return new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  }
}
