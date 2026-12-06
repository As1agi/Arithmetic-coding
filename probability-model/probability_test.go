package probability

import "testing"

func TestLoopWordsCarriesLastWordAcrossLines(t *testing.T) {
	model := probability{}
	unique := 0
	previousWord := loopWords([]string{"first", "second"}, model, "", &unique)
	previousWord = loopWords([]string{"third"}, model, previousWord, &unique)

	if got := model["first"]["second"]; got != 1 {
		t.Errorf("frequency of first -> second = %v, want 1", got)
	}
	if got := model["second"]["third"]; got != 1 {
		t.Errorf("frequency of second -> third = %v, want 1", got)
	}
	if _, ok := model["third"]; !ok {
		t.Error("last word was not added to the model")
	}
}
