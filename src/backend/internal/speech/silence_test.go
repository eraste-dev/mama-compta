package speech

import (
	"encoding/binary"
	"testing"
)

func TestSilenceIsAValidOneSecondWav(t *testing.T) {
	wav := Silence()
	if string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" || string(wav[36:40]) != "data" {
		t.Fatalf("en-tête : %q", wav[:44])
	}
	data := binary.LittleEndian.Uint32(wav[40:44])
	if int(data) != len(wav)-44 || data != 16000*2 {
		t.Fatalf("taille des données : %d pour %d octets", data, len(wav))
	}
	for _, b := range wav[44:] {
		if b != 0 {
			t.Fatal("le son doit être muet")
		}
	}
}
