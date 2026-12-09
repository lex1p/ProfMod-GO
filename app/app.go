package app
import (
	"strings"
	"github.com/lex1p/profmod-go/src"
)

type  ProfMod struct{
	badWords string
	keyWords []string
}

var profaneList = src.ProfaneBucket
var detectedBadWords = []string{}

// Test returns a boolean
func (p *ProfMod) Test(badWord string) bool{
	p.keyWords = profaneList
	dict := p.keyWords

	for _, word := range dict{
		isBadWord := strings.Contains(badWord,word);

		if isBadWord {
			detectedBadWords = append(detectedBadWords, word)
		}
	}

	if len(detectedBadWords) != 0 {
		return  true
	}
	return false
}

// Show list of profane words
func (p *ProfMod) Show(badWord string) []string {
	p.Test(badWord)
	return  detectedBadWords
}

// Replaces all matched profane words with a string
func (p *ProfMod) Sanitize(badWord string) string {
	p.Test(badWord);
	depharasedSentnece := badWord

	for _,phrase := range profaneList{
		depharasedSentnece = strings.ReplaceAll(depharasedSentnece, phrase, "*****")
		
	}
	return  depharasedSentnece
}