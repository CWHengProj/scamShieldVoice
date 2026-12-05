export type PersonaId =
  | 'chinese_uncle'
  | 'chinese_auntie'
  | 'malay_uncle'
  | 'malay_auntie'
  | 'tamil_uncle'
  | 'tamil_auntie';

export type Tone = 'urgent' | 'relaxed';

export interface PersonaOption {
  id: PersonaId;
  label: string;
  displayName: string;
  avatarText: string;
  avatarColor: string;
}

export interface AudioClip {
  id: number;
  bulletin_id: number;
  persona: PersonaId;
  tone: Tone;
  script: string;
  object_key: string;
  mime_type: string;
  audio_source: string;
  duration_sec: number;
  audio_url?: string;
}

export interface Bulletin {
  id: number;
  source_guid: string;
  title: string;
  scam_type: string;
  summary: string;
  safety_tips: string[];
  source_url: string;
  poster_url: string;
  published_at: string;
  audio_clips: AudioClip[];
}

export interface PaginatedBulletins {
  items: Bulletin[];
  page: number;
  limit: number;
  total_items: number;
  total_pages: number;
}

export interface ChatMessage {
  id: string;
  senderName: string;
  senderRole: 'self' | 'elderly' | 'system';
  senderColor: string;
  timestamp: string;
  text?: string;
  bulletin?: Bulletin;
  persona?: PersonaOption;
  tone?: Tone;
  clip?: AudioClip;
  showTranscript?: boolean;
  isPlaying?: boolean;
  progressPct?: number;
}

export const PERSONA_OPTIONS: PersonaOption[] = [
  {
    id: 'chinese_uncle',
    label: 'Chinese Uncle',
    displayName: 'Uncle Ah Seng',
    avatarText: 'AS',
    avatarColor: '#008069'
  },
  {
    id: 'chinese_auntie',
    label: 'Chinese Auntie',
    displayName: 'Auntie Mei Ling',
    avatarText: 'ML',
    avatarColor: '#c2185b'
  },
  {
    id: 'malay_uncle',
    label: 'Malay Uncle',
    displayName: 'Pak Cik Hamid',
    avatarText: 'PH',
    avatarColor: '#1565c0'
  },
  {
    id: 'malay_auntie',
    label: 'Malay Auntie',
    displayName: 'Mak Cik Aminah',
    avatarText: 'MA',
    avatarColor: '#6a1b9a'
  },
  {
    id: 'tamil_uncle',
    label: 'Tamil Uncle',
    displayName: 'Uncle Muthu',
    avatarText: 'UM',
    avatarColor: '#e65100'
  },
  {
    id: 'tamil_auntie',
    label: 'Tamil Auntie',
    displayName: 'Aunty Priya',
    avatarText: 'AP',
    avatarColor: '#00838f'
  }
];
