package speech

import "encoding/binary"

const (
	sampleRate  = 16000 // Hz, celui que Whisper attend
	silenceSize = sampleRate * 2
)

// Silence retourne une seconde de silence en WAV (mono, 16 bits). Elle sert à tester un
// fournisseur de transcription sans aucun enregistrement réel (FR-030).
func Silence() []byte {
	wav := make([]byte, 44+silenceSize)
	copy(wav[0:], "RIFF")
	binary.LittleEndian.PutUint32(wav[4:], uint32(36+silenceSize))
	copy(wav[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:], 16)           // taille du bloc fmt
	binary.LittleEndian.PutUint16(wav[20:], 1)            // PCM
	binary.LittleEndian.PutUint16(wav[22:], 1)            // mono
	binary.LittleEndian.PutUint32(wav[24:], sampleRate)   // fréquence
	binary.LittleEndian.PutUint32(wav[28:], sampleRate*2) // octets par seconde
	binary.LittleEndian.PutUint16(wav[32:], 2)            // octets par échantillon
	binary.LittleEndian.PutUint16(wav[34:], 16)           // bits
	copy(wav[36:], "data")
	binary.LittleEndian.PutUint32(wav[40:], silenceSize)
	return wav
}
