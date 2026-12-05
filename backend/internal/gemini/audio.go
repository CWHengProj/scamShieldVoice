package gemini

import (
	"encoding/binary"
	"math"
)

const (
	defaultSampleRate    = 24000
	defaultChannels      = 1
	defaultBitsPerSample = 16
)

// WrapPCMToWAV prepends a standard 44-byte RIFF/WAVE header to raw signed little-endian PCM data.
func WrapPCMToWAV(pcm []byte, sampleRate, channels, bitsPerSample int) ([]byte, float64) {
	if sampleRate <= 0 {
		sampleRate = defaultSampleRate
	}
	if channels <= 0 {
		channels = defaultChannels
	}
	if bitsPerSample <= 0 {
		bitsPerSample = defaultBitsPerSample
	}

	byteRate := sampleRate * channels * (bitsPerSample / 8)
	blockAlign := channels * (bitsPerSample / 8)
	dataSize := len(pcm)
	riffSize := 36 + dataSize

	wav := make([]byte, 44+dataSize)
	copy(wav[0:4], "RIFF")
	binary.LittleEndian.PutUint32(wav[4:8], uint32(riffSize))
	copy(wav[8:12], "WAVE")
	copy(wav[12:16], "fmt ")
	binary.LittleEndian.PutUint32(wav[16:20], 16) // PCM fmt chunk size
	binary.LittleEndian.PutUint16(wav[20:22], 1)  // PCM format
	binary.LittleEndian.PutUint16(wav[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(wav[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(wav[28:32], uint32(byteRate))
	binary.LittleEndian.PutUint16(wav[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(wav[34:36], uint16(bitsPerSample))
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[40:44], uint32(dataSize))
	copy(wav[44:], pcm)

	duration := 0.0
	if byteRate > 0 {
		duration = float64(dataSize) / float64(byteRate)
	}
	return wav, math.Round(duration*10) / 10
}

// GenerateFallbackChimeWAV produces a gentle WhatsApp-friendly notification chime WAV
// when GEMINI_API_KEY is not configured in local fallback mode.
func GenerateFallbackChimeWAV(isUrgent bool) ([]byte, float64) {
	const sampleRate = 24000
	durationSec := 1.6
	if isUrgent {
		durationSec = 1.4
	}
	numSamples := int(float64(sampleRate) * durationSec)
	pcm := make([]byte, numSamples*2)

	freq1 := 440.0
	freq2 := 554.37
	if isUrgent {
		freq1 = 587.33
		freq2 = 783.99
	}

	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		freq := freq1
		if t > durationSec*0.45 {
			freq = freq2
		}
		// Smooth envelope to avoid clicks.
		env := 1.0
		if t < 0.03 {
			env = t / 0.03
		} else if t > durationSec-0.15 {
			env = (durationSec - t) / 0.15
		}
		if env < 0 {
			env = 0
		}
		sample := int16(math.Sin(2*math.Pi*freq*t) * 6500 * env)
		binary.LittleEndian.PutUint16(pcm[i*2:i*2+2], uint16(sample))
	}

	return WrapPCMToWAV(pcm, sampleRate, 1, 16)
}
