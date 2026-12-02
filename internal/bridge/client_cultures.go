// Original Polyfin v0.100.1 Jellyfin culture list (MIT).
package bridge
import (
 "sync"

 "github.com/martaxi-boss/Vivoapk/internal/clientprefs"
)
type CultureDto struct {
	Name                        string
	DisplayName                 string
	TwoLetterISOLanguageName    string
	ThreeLetterISOLanguageName  string
	ThreeLetterISOLanguageNames []string
}

// cultures lists the ISO 639-2 languages. Their three-letter code is the
// bibliographic one ("fre"), which apps save as the user's language
// preferences; ThreeLetterISOLanguageNames adds the terminology one
// ("fra"). A language without an ISO 639-1 code has an empty two-letter
// one.
var clientCultures = sync.OnceValue(func() []CultureDto {
	languages := clientprefs.Languages()
	result := make([]CultureDto, len(languages))
	for i, language := range languages {
		codes := []string{language.Bibliographic}
		if language.Terminology != "" {
			codes = append(codes, language.Terminology)
		}
		result[i] = CultureDto{
			Name:                        language.Name,
			DisplayName:                 language.Name,
			TwoLetterISOLanguageName:    language.Alpha2,
			ThreeLetterISOLanguageName:  language.Bibliographic,
			ThreeLetterISOLanguageNames: codes,
		}
	}
	return result
})
