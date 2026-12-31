package secondaryunit

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/poetic-systems/go-projectusat/pkg/address/parser/claim"
	"github.com/poetic-systems/go-projectusat/pkg/address/parser/token"
	"github.com/poetic-systems/go-projectusat/pkg/streetsuffixes"
	"github.com/poetic-systems/go-projectusat/pkg/textutil"
)

// Claims returns every reading of tokens this package can support.
//
// A designator the standard marks as numbered is claimed together with its
// number, as one indivisible reading: APT 4B assigns both the designator and
// the secondary number, and a parser that took one without the other would
// have a reading this package never offered. Such a designator standing alone
// is not claimed at all. A lone APT is not weak evidence of a secondary unit,
// it is a fragment of a pattern that did not match.
//
// Designators the standard marks as unnumbered — BSMT, LBBY, REAR — are
// claimed on their own, because standing alone is the whole of what they look
// like.
//
// What can be a unit number is not restricted. Unit numbers are not reliably
// numeric, and a landlord is free to name a unit anything at all, so refusing
// a reading because the number does not look like one would drop real
// addresses. The shape of the number sets the confidence instead: APT 4B is
// exact, KEY WEST is a reading worth offering and losing.
//
// The tokenizer keeps #234 as one token. Publication 28 §213.2 requires a
// space between the pound sign and the secondary number on a standardized
// record; that is output, not a restriction on what arrives. The glued form
// is the same numbered-hash reading as "# 234", and the part values are "#"
// and the number so a caller that accepts the claim still writes "# 234".
//
// A unit number standing alone on a line between two others — "123 MAIN ST /
// 9 / SPRINGFIELD IL 62701" — is the unit written without its designator, and
// is claimed as the same numbered-hash reading "#9" on that line gets; a floor
// written 2FL there is FL 2. So is one alone on the first line with two lines
// below it, the Publication 28 style with the unit on the line above the
// street. See bareUnit.
func Claims(tokens []token.Token) []claim.Claim {
	var claims []claim.Claim

	for i, t := range tokens {
		// A designator like "Apt." keeps its period: the tokenizer only drops
		// a token that is punctuation alone, not punctuation glued to a word.
		clean := textutil.StripPunctuation(t.Text, textutil.StripOptions{
			KeepHyphen: true,
		})

		info, err := Info(clean)
		if err != nil {
			if number, ok := gluedHashNumber(clean); ok {
				claims = append(claims, gluedClaim(i, hashUnit.Short, number, claim.ConfidenceExact))
			} else if c, ok := gluedHyphenClaim(i, clean); ok {
				claims = append(claims, c)
			} else if designator, number, ok := bareUnit(tokens, i, clean); ok {
				claims = append(claims, gluedClaim(i, designator, number, claim.ConfidenceLikely))
			} else if c, ok := numberFirstUnit(tokens, i, clean); ok {
				claims = append(claims, c)
			}
			continue
		}

		designator := claim.ClaimPart{
			Start:  i,
			Length: 1,
			Part:   claim.PartSecondaryDesignator,
			Value:  info.Short,
		}

		if !info.Numbered {
			claims = append(claims, claim.Claim{
				Confidence: designatorConfidence(clean, info),
				Parts:      []claim.ClaimPart{designator},
			})

			continue
		}

		if i+1 >= len(tokens) {
			continue
		}

		claims = append(claims, claim.Claim{
			Confidence: numberedConfidence(clean, info, tokens[i+1].Text),
			Parts: []claim.ClaimPart{
				designator,
				{
					Start:  i + 1,
					Length: 1,
					Part:   claim.PartSecondaryNumber,
					Value:  strings.ToUpper(tokens[i+1].Text),
				},
			},
		})
	}

	return claims
}

// gluedHashNumber reports the unit number in a single token of the shape
// "#" + number. The tokenizer does not split #234, and that is how the
// Project US@ examples write a private mailbox and how a great deal of real
// data writes a unit.
func gluedHashNumber(text string) (string, bool) {
	if len(text) < 2 || text[0] != '#' {
		return "", false
	}

	number := strings.ToUpper(text[1:])
	if !looksLikeUnitNumber(number) {
		return "", false
	}

	return number, true
}

// unitNumberShape is a unit number as it is written with no designator ahead
// of it: digits, digits then a letter, a letter then digits, a letter alone,
// or digits and a letter joined by a hyphen — 9, 9A, A9, C, 9-A, A-9. It is
// deliberately narrower than looksLikeUnitNumber, which only rates a number a
// designator has already introduced. Here the shape is the only evidence there
// is, so a word, a fraction or a range of digits like 61-20 is left alone.
//
// A letter alone is any letter but N, S, E and W. Claimed as a unit, a lone
// direction letter lets the street line reach over its line, and ordinarystreet
// then reads it as the postdirectional: "123 MAIN ST / E" becomes 123 MAIN ST
// E, a real looking street that is not the one written. LineClaim takes it, where
// the street line is already closed.
var unitNumberShape = regexp.MustCompile(`^(\d+[A-Z]?|[A-Z]\d+|[A-DF-MO-RT-VX-Z]|\d+-[A-Z]|[A-Z]-\d+)$`)

// bareFloorShape is a floor written as one token with no space: digits, an
// optional ordinal suffix, then FL or FLR — 2FL, 3FLR, 2NDFL. The designator
// is FL and the digits are its number, so 2FL is FL 2.
var bareFloorShape = regexp.MustCompile(`^(\d+)(?:ST|ND|RD|TH)?(FL)R?$`)

// bareUnit reports the designator and number in token i when it is a unit
// standing alone on its line, either between two lines of the address or on
// the first line with two lines below it (#308).
//
// Between two lines, the shape is data-entry practice rather than Publication 28 guidance: a
// form or record with a second address line puts the unit there, as FHIR
// Address.line[1] does, and the designator is often left off. Publication 28
// §213.3 puts a unit that does not fit on the street line on the line above
// it, not below (see addresstypes). Written below the street with a designator
// — "#9", "APT 9" — it is already read as the unit, so only the missing
// designator is new here.
//
// A unit number is the numbered-hash reading "#9" gets: Project US@ writes #
// when the correct designation is not known. A floor, 2FL, names its
// designator, and is read as FL with its number.
//
// The reading is ConfidenceLikely: the token is contested, because a house
// number or a street name can take the same digits, and a reading rated Weak
// would cap every candidate that accepts it below the one that swallows "9"
// into the street name. Which line it is in the address is not this package's
// to settle, so the parser still decides whether the line below is the last
// line and the line above the street.
//
// The same unit on the first line, with two lines below it — "9 / 123 MAIN ST
// / SPRINGFIELD IL 62701" — is the Publication 28 style: §213.3 puts a unit
// that does not fit on the street line on the line above it, and a unit
// written there with its designator is already read (see addresstypes). Only
// the missing designator is new here too. A business or building name can sit
// on that line, but one written as a bare 9, C or 4-B is far rarer than a
// unit whose designator was dropped, and the reading that leaves the line
// unaccounted for is still offered.
//
// Sharing its line, the same token is a house number or part of a name. On the
// last line, or on the first line with fewer than two lines below it, it has
// no street line and last line to sit beside.
func bareUnit(tokens []token.Token, i int, text string) (designator, number string, ok bool) {
	if !aloneBetweenLines(tokens, i) {
		return "", "", false
	}

	return bareUnitParts(text)
}

// TrailingClaim returns the claim on token i as a unit written without its
// designator at the end of a street line, the 9 of "123 MAIN ST 9" (#312). It
// takes the shapes bareUnit takes, at the same ConfidenceLikely.
//
// Claims does not offer it, because the token alone does not say it: the same 9
// ends COUNTY ROAD 9. Only an address type that has found the street ahead of
// the token can ask, and the reading that keeps the token in the street name has
// to be offered beside it.
func TrailingClaim(tokens []token.Token, i int) (claim.Claim, bool) {
	designator, number, ok := bareUnitParts(textutil.StripPunctuation(tokens[i].Text, textutil.StripOptions{
		KeepHyphen: true,
	}))
	if !ok {
		return claim.Claim{}, false
	}

	return gluedClaim(i, designator, number, claim.ConfidenceLikely), true
}

// maxUnitLineChars is the most characters the words of a unit line other than
// its designator may total. It is a judgment (#310), not a rule of the standard.
const maxUnitLineChars = 5

// LineClaim returns the claim on the line from start to end as a unit, when it
// might be one: 12 D, W GATE, 3RD, 9A9, E, WEST BLDG (#310). It has at most one
// numbered designator, opening or closing the line, and one or two other words
// of at most maxUnitLineChars together, which are the number. Without a
// designator one of those words has to look like a unit number, so PVT is not
// claimed, and the designator is #, as in bareUnit. A word that is a street
// suffix, 3RD ST, is not a unit.
//
// Claims does not offer it, because the line alone does not say it: C MART above
// a street is a business. Only an address type that has found the street line
// above can ask, and the reading of the line as a street has to be offered
// beside it.
func LineClaim(tokens []token.Token, start, end int) (claim.Claim, bool) {
	if end <= start || end-start > 3 || tokens[start].Line != tokens[end-1].Line {
		return claim.Claim{}, false
	}

	designator := claim.ClaimPart{Start: start, Length: end - start, Part: claim.PartSecondaryDesignator, Value: hashUnit.Short}
	number := claim.ClaimPart{Start: start, Length: end - start, Part: claim.PartSecondaryNumber}

	var words []string
	var named, numbered bool
	chars := 0
	for i := start; i < end; i++ {
		word := strings.ToUpper(textutil.StripPunctuation(tokens[i].Text, textutil.StripOptions{KeepHyphen: true}))

		if info, err := Info(word); err == nil {
			if named || !info.Numbered || (i != start && i != end-1) {
				return claim.Claim{}, false
			}
			named = true
			designator.Start, designator.Length, designator.Value = i, 1, info.Short
			number.Length--
			if i == start {
				number.Start++
			}

			continue
		}

		// A street suffix makes the line a street far more than a unit: 3RD ST
		// and N ST are cross streets, not units (#310).
		if _, err := streetsuffixes.Info(word, false); err == nil {
			return claim.Claim{}, false
		}

		words = append(words, word)
		chars += utf8.RuneCountInString(word)
		numbered = numbered || looksLikeUnitNumber(word)
	}
	if len(words) == 0 || len(words) > 2 || chars > maxUnitLineChars || !(named || numbered) {
		return claim.Claim{}, false
	}
	number.Value = strings.Join(words, " ")

	return claim.Claim{
		Confidence: claim.ConfidenceLikely,
		Parts:      []claim.ClaimPart{designator, number},
	}, true
}

// bareUnitParts reports the designator and number text gives when it has the
// shape of a unit written without a designator, wherever it stands.
func bareUnitParts(text string) (designator, number string, ok bool) {
	upper := strings.ToUpper(text)
	if m := bareFloorShape.FindStringSubmatch(upper); m != nil {
		info, err := Info(m[2])
		if err == nil {
			return info.Short, m[1], true
		}
	}

	if !unitNumberShape.MatchString(upper) {
		return "", "", false
	}

	return hashUnit.Short, upper, true
}

// numberFirstUnit returns the claim on tokens i and i+1 when they are a unit
// written number first, "2 FL", "3RD FLOOR", "2 STE" or "C BLDG", and nothing
// else is on their line, which sits where a unit line can (#310). The
// designator follows its number here, but the words are the same: 2 STE is
// STE 2, as 2FL is FL 2. The designator is any the standard marks as numbered,
// so no designator is special-cased, and the number takes the shape a bare
// unit number takes (see unitNumberShape); only a floor also takes an ordinal
// ending, 3RD FLOOR. A house number and a street named FL, or any other pair
// of tokens, is not claimed; the parser's street data still has the other
// reading to choose against.
func numberFirstUnit(tokens []token.Token, i int, text string) (claim.Claim, bool) {
	if i+1 >= len(tokens) || !loneLine(tokens, i, 2) {
		return claim.Claim{}, false
	}

	word := textutil.StripPunctuation(tokens[i+1].Text, textutil.StripOptions{})

	info, err := Info(word)
	if err != nil || !info.Numbered {
		return claim.Claim{}, false
	}

	number := strings.ToUpper(text)
	if !unitNumberShape.MatchString(number) {
		m := floorNumberShape.FindStringSubmatch(number)
		if m == nil || info.Short != "FL" {
			return claim.Claim{}, false
		}

		number = m[1]
	}

	return claim.Claim{
		Confidence: claim.ConfidenceLikely,
		Parts: []claim.ClaimPart{
			{Start: i, Length: 1, Part: claim.PartSecondaryNumber, Value: number},
			{Start: i + 1, Length: 1, Part: claim.PartSecondaryDesignator, Value: info.Short},
		},
	}, true
}

// floorNumberShape is the number of a floor written ahead of its designator:
// digits and an optional ordinal ending, 2, 2ND.
var floorNumberShape = regexp.MustCompile(`^(\d+)(?:ST|ND|RD|TH)?$`)

// aloneBetweenLines reports whether token i is alone on its line and that line
// sits where a unit line can: between two lines of the address, or first with
// at least two lines below it.
func aloneBetweenLines(tokens []token.Token, i int) bool {
	return loneLine(tokens, i, 1)
}

// loneLine reports whether the n tokens from i are all of their line and that
// line sits where a unit line can.
func loneLine(tokens []token.Token, i, n int) bool {
	last := i + n - 1
	if last+1 >= len(tokens) {
		return false
	}

	line := tokens[i].Line
	if tokens[last].Line != line || tokens[last+1].Line <= line {
		return false
	}

	if i > 0 {
		return tokens[i-1].Line < line
	}

	below := tokens[last+1].Line
	for _, t := range tokens[last+2:] {
		if t.Line > below {
			return true
		}
	}

	return false
}

// gluedHyphenClaim is the numbered reading over one token of the shape
// designator + "-" + number, as in SUITE-209. Project US@ writes the business
// address example that way (p. 33) and expects STE 209. Only a designator the
// standard marks as numbered is read, so a hyphenated street number like 61-20
// is left alone.
func gluedHyphenClaim(i int, text string) (claim.Claim, bool) {
	word, number, ok := strings.Cut(text, "-")
	if !ok {
		return claim.Claim{}, false
	}

	info, err := Info(word)
	if err != nil || !info.Numbered {
		return claim.Claim{}, false
	}

	number = strings.ToUpper(number)
	if !looksLikeUnitNumber(number) {
		return claim.Claim{}, false
	}

	return gluedClaim(i, info.Short, number, designatorConfidence(word, info)), true
}

// gluedClaim is the numbered reading over one glued token. Both parts cover
// that token: Value is what the part says, the token is what it covers.
func gluedClaim(i int, short, number string, confidence claim.Confidence) claim.Claim {
	return claim.Claim{
		Confidence: confidence,
		Parts: []claim.ClaimPart{
			{
				Start:  i,
				Length: 1,
				Part:   claim.PartSecondaryDesignator,
				Value:  short,
			},
			{
				Start:  i,
				Length: 1,
				Part:   claim.PartSecondaryNumber,
				Value:  number,
			},
		},
	}
}

// numberedConfidence rates a designator claimed together with its number.
//
// A number that looks like one leaves the rating to the designator. A number
// that does not drops the whole reading to contested: KEY WEST is a city far
// more often than it is unit WEST of a key, and the same is true of any
// designator followed by an ordinary word. The reading is still offered —
// someone will have named a unit KEY WEST — it just loses to anything else
// competing for those tokens.
func numberedConfidence(text string, info *SecondaryUnit, number string) claim.Confidence {
	if !looksLikeUnitNumber(number) {
		return claim.ConfidenceLikely
	}

	return designatorConfidence(text, info)
}

// looksLikeUnitNumber reports whether a token reads as a unit number: a digit
// anywhere, or a single letter written once or repeated, which covers 4B, 200,
// UNIT A, and UNIT AA alike.
//
// This is not a test of whether the token can be a unit number. Anything can.
// It only separates the ordinary case from the one worth doubting.
func looksLikeUnitNumber(text string) bool {
	if strings.ContainsFunc(text, unicode.IsDigit) {
		return true
	}

	// One letter, or one letter repeated: AA, BB, CCC (#310).
	first, _ := utf8.DecodeRuneInString(text)
	if !unicode.IsLetter(first) {
		return false
	}

	return strings.Trim(text, string(first)) == ""
}

// designatorConfidence rates a matched token. The standard abbreviation is a
// code; the spelled out word is ordinary English that appears in street and
// business names, where FRONT, REAR, SIDE, KEY, and LOWER all turn up.
func designatorConfidence(text string, info *SecondaryUnit) claim.Confidence {
	if strings.ToUpper(text) == info.Short {
		return claim.ConfidenceExact
	}

	return claim.ConfidenceStrong
}
