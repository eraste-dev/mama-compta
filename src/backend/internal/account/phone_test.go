package account

import (
	"errors"
	"testing"
)

func TestNormalizeAcceptsCommonWritings(t *testing.T) {
	for _, input := range []string{
		"0700000001", "07 00 00 00 01", "07.00.00.00.01", "+225 07 00 00 00 01", "00225 0700000001", "2250700000001", "(07) 00-00-00-01",
	} {
		got, err := Normalize(input)
		if err != nil || got != "+2250700000001" {
			t.Errorf("Normalize(%q) = %q, %v", input, got, err)
		}
	}
}

func TestNormalizeRefusesWhatIsNotATenDigitNumber(t *testing.T) {
	for _, input := range []string{"", "070000000", "07000000011", "abcdefghij", "07 00 00 00 0x", "+33 6 12 34 56 78", "07+0000001"} {
		if _, err := Normalize(input); !errors.Is(err, ErrInvalidPhone) {
			t.Errorf("Normalize(%q) devait être refusé, erreur : %v", input, err)
		}
	}
}

func TestMaskKeepsOnlyTheLastTwoDigits(t *testing.T) {
	if got := Mask("+2250700000042"); got != "+225 •• •• •• •• 42" {
		t.Fatalf("masque : %q", got)
	}
}
