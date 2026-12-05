package model

import "time"

// Persona identifies one of the six Singaporean uncle/auntie voice personas.
type Persona string

const (
	PersonaChineseUncle  Persona = "chinese_uncle"
	PersonaChineseAuntie Persona = "chinese_auntie"
	PersonaMalayUncle    Persona = "malay_uncle"
	PersonaMalayAuntie   Persona = "malay_auntie"
	PersonaTamilUncle    Persona = "tamil_uncle"
	PersonaTamilAuntie   Persona = "tamil_auntie"
)

// Tone identifies the emotional delivery of a voice clip.
type Tone string

const (
	ToneUrgent  Tone = "urgent"
	ToneRelaxed Tone = "relaxed"
)

// PersonaSpec describes UI and TTS metadata for a persona.
type PersonaSpec struct {
	ID          Persona `json:"id"`
	Label       string  `json:"label"`
	DisplayName string  `json:"display_name"`
	AccentCue   string  `json:"accent_cue"`
	VoiceName   string  `json:"-"`
}

// AllPersonas returns the six supported Singaporean uncle/auntie personas in display order.
func AllPersonas() []PersonaSpec {
	return []PersonaSpec{
		{
			ID:          PersonaChineseUncle,
			Label:       "Chinese Uncle",
			DisplayName: "Uncle Ah Seng",
			AccentCue:   "chinese singaporean uncle",
			VoiceName:   "Charon",
		},
		{
			ID:          PersonaChineseAuntie,
			Label:       "Chinese Auntie",
			DisplayName: "Auntie Mei Ling",
			AccentCue:   "chinese singaporean auntie",
			VoiceName:   "Aoede",
		},
		{
			ID:          PersonaMalayUncle,
			Label:       "Malay Uncle",
			DisplayName: "Pak Cik Hamid",
			AccentCue:   "malay singaporean uncle",
			VoiceName:   "Fenrir",
		},
		{
			ID:          PersonaMalayAuntie,
			Label:       "Malay Auntie",
			DisplayName: "Mak Cik Aminah",
			AccentCue:   "malay singaporean auntie",
			VoiceName:   "Leda",
		},
		{
			ID:          PersonaTamilUncle,
			Label:       "Tamil Uncle",
			DisplayName: "Uncle Muthu",
			AccentCue:   "tamil singaporean uncle",
			VoiceName:   "Orus",
		},
		{
			ID:          PersonaTamilAuntie,
			Label:       "Tamil Auntie",
			DisplayName: "Aunty Priya",
			AccentCue:   "tamil singaporean auntie",
			VoiceName:   "Kore",
		},
	}
}

// AllTones returns the two supported emotional tones.
func AllTones() []Tone {
	return []Tone{ToneUrgent, ToneRelaxed}
}

// FindPersona returns the PersonaSpec for the given ID if valid.
func FindPersona(id Persona) (PersonaSpec, bool) {
	for _, p := range AllPersonas() {
		if p.ID == id {
			return p, true
		}
	}
	return PersonaSpec{}, false
}

// IsValidTone reports whether t is a supported tone.
func IsValidTone(t Tone) bool {
	return t == ToneUrgent || t == ToneRelaxed
}

// ScriptKey returns the canonical lookup key for a persona and tone pair.
func ScriptKey(p Persona, t Tone) string {
	return string(p) + "_" + string(t)
}

// Bulletin represents a digested ScamShield bulletin stored in PostgreSQL.
type Bulletin struct {
	ID          int64       `json:"id"`
	SourceGUID  string      `json:"source_guid"`
	Title       string      `json:"title"`
	ScamType    string      `json:"scam_type"`
	Summary     string      `json:"summary"`
	SafetyTips  []string    `json:"safety_tips"`
	SourceURL   string      `json:"source_url"`
	PosterURL   string      `json:"poster_url"`
	PublishedAt time.Time   `json:"published_at"`
	CreatedAt   time.Time   `json:"created_at"`
	AudioClips  []AudioClip `json:"audio_clips"`
}

// AudioClip represents one generated voice file stored in S3 and indexed in PostgreSQL.
type AudioClip struct {
	ID          int64     `json:"id"`
	BulletinID  int64     `json:"bulletin_id"`
	Persona     Persona   `json:"persona"`
	Tone        Tone      `json:"tone"`
	Script      string    `json:"script"`
	ObjectKey   string    `json:"object_key"`
	MimeType    string    `json:"mime_type"`
	AudioSource string    `json:"audio_source"` // "gemini" or "fallback"
	DurationSec float64   `json:"duration_sec"`
	AudioURL    string    `json:"audio_url,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// PaginatedBulletins is the paginated API response for bulletins.
type PaginatedBulletins struct {
	Items      []Bulletin `json:"items"`
	Page       int        `json:"page"`
	Limit      int        `json:"limit"`
	TotalItems int        `json:"total_items"`
	TotalPages int        `json:"total_pages"`
}
