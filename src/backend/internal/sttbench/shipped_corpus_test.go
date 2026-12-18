package sttbench

import "testing"

// Le corpus livré doit être cohérent : dites correctement, ses phrases redonnent leur montant.
// Sinon une erreur du corpus passerait pour une erreur du fournisseur.
func TestShippedCorpusIsConsistent(t *testing.T) {
	corpus, err := LoadCorpus("../../../eval/stt/corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, clip := range corpus.Clips {
		if !AmountMatches(clip.Text, clip.Amount) {
			t.Errorf("%s : %q ne redonne pas %d", clip.ID, clip.Text, clip.Amount)
		}
		if WordErrorRate(clip.Text, clip.Text) != 0 {
			t.Errorf("%s : le WER d'une phrase avec elle-même doit être nul", clip.ID)
		}
	}
}
