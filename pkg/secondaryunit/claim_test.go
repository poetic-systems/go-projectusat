package secondaryunit_test

import (
	"testing"

	"github.com/poetic-systems/go-projectusat/pkg/address/parser/claim"
	"github.com/poetic-systems/go-projectusat/pkg/address/parser/token"
	"github.com/poetic-systems/go-projectusat/pkg/secondaryunit"
)

// reading is a claim part flattened to the token text it covers, so cases read
// as "these words, claimed as this part, this strongly".
type reading struct {
	text       string
	part       claim.Part
	confidence claim.Confidence
	value      string
}

// flatten expands each claim into one reading per part, so a numbered
// designator and its number appear as two consecutive rows. That they belong
// to one claim is what TestNumberedDesignatorIsOneClaim pins.
func flatten(tokens []token.Token, claims []claim.Claim) []reading {
	out := make([]reading, 0, len(claims))
	for _, c := range claims {
		for _, p := range c.Parts {
			out = append(out, reading{
				token.Join(tokens[p.Start:p.End()]),
				p.Part,
				c.Confidence,
				p.Value,
			})
		}
	}

	return out
}

func TestClaims(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []reading
	}{
		{
			name: "standard abbreviation is exact",
			in:   "APT 4B",
			want: []reading{
				{"APT", claim.PartSecondaryDesignator, claim.ConfidenceExact, "APT"},
				{"4B", claim.PartSecondaryNumber, claim.ConfidenceExact, "4B"},
			},
		},
		{
			name: "spelled out designator is strong",
			in:   "APARTMENT 4B",
			want: []reading{
				{"APARTMENT", claim.PartSecondaryDesignator, claim.ConfidenceStrong, "APT"},
				{"4B", claim.PartSecondaryNumber, claim.ConfidenceStrong, "4B"},
			},
		},
		{
			// A unit number need not contain a digit at all.
			name: "single letter unit number",
			in:   "UNIT A",
			want: []reading{
				{"UNIT", claim.PartSecondaryDesignator, claim.ConfidenceExact, "UNIT"},
				{"A", claim.PartSecondaryNumber, claim.ConfidenceExact, "A"},
			},
		},
		{
			// The standard's designator for a numbered unit of unknown type.
			name: "hash designator",
			in:   "# 4B",
			want: []reading{
				{"#", claim.PartSecondaryDesignator, claim.ConfidenceExact, "#"},
				{"4B", claim.PartSecondaryNumber, claim.ConfidenceExact, "4B"},
			},
		},
		{
			// The tokenizer keeps #234 as one token. Publication 28 §213.2's
			// space is the standardized form, not a filter on input. Same
			// confidence and values as the spaced reading.
			name: "hash glued to its number",
			in:   "#234",
			want: []reading{
				{"#234", claim.PartSecondaryDesignator, claim.ConfidenceExact, "#"},
				{"#234", claim.PartSecondaryNumber, claim.ConfidenceExact, "234"},
			},
		},
		{
			name: "hash glued to an alphanumeric unit number",
			in:   "123 MAIN ST #4B",
			want: []reading{
				{"#4B", claim.PartSecondaryDesignator, claim.ConfidenceExact, "#"},
				{"#4B", claim.PartSecondaryNumber, claim.ConfidenceExact, "4B"},
			},
		},
		{
			// #WEST is one token and WEST is not a unit number, so there is
			// no glued reading. The spaced KEY WEST case is offered because
			// those are two tokens and a numbered designator always takes
			// the next word.
			name: "hash glued to an ordinary word is not claimed",
			in:   "#WEST",
			want: []reading{},
		},
		{
			// An unnumbered designator standing alone is the whole pattern.
			name: "unnumbered designator",
			in:   "BSMT",
			want: []reading{
				{"BSMT", claim.PartSecondaryDesignator, claim.ConfidenceExact, "BSMT"},
			},
		},
		{
			// A numbered designator without a number is a fragment of a pattern
			// that did not match, not weak evidence of a secondary unit.
			name: "numbered designator alone is not claimed",
			in:   "APT",
			want: []reading{},
		},
		{
			// Nothing rules out a unit named WEST, so the reading is offered.
			// It is contested rather than refused: KEY WEST is a city far more
			// often than it is unit WEST of a key.
			name: "designator followed by an ordinary word is contested",
			in:   "KEY WEST",
			want: []reading{
				{"KEY", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "KEY"},
				{"WEST", claim.PartSecondaryNumber, claim.ConfidenceLikely, "WEST"},
			},
		},
		{
			// A unit number may be several letters. PENTHOUSE is also an
			// unnumbered designator in its own right, so the same token is
			// claimed twice over and the parser is left both readings.
			name: "multi letter unit number is contested",
			in:   "APT PENTHOUSE",
			want: []reading{
				{"APT", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "APT"},
				{"PENTHOUSE", claim.PartSecondaryNumber, claim.ConfidenceLikely, "PENTHOUSE"},
				{"PENTHOUSE", claim.PartSecondaryDesignator, claim.ConfidenceStrong, "PH"},
			},
		},
		{
			name: "not a designator",
			in:   "MAIN",
			want: []reading{},
		},
		{
			// The tokenizer drops the period from "APT." (#236), so the
			// abbreviation is claimed, exactly, as written without it.
			name: "punctuated abbreviation is still exact",
			in:   "APT. 4B",
			want: []reading{
				{"APT", claim.PartSecondaryDesignator, claim.ConfidenceExact, "APT"},
				{"4B", claim.PartSecondaryNumber, claim.ConfidenceExact, "4B"},
			},
		},
		{
			name: "punctuated unnumbered designator",
			in:   "BSMT.",
			want: []reading{
				{"BSMT", claim.PartSecondaryDesignator, claim.ConfidenceExact, "BSMT"},
			},
		},
		{
			// #308: a unit number alone on a line between two others is a
			// unit written without its designator. Only its shape says so.
			name: "bare unit number alone on a middle line",
			in:   "123 MAIN ST\n9\nSPRINGFIELD IL 62701",
			want: []reading{
				{"9", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "#"},
				{"9", claim.PartSecondaryNumber, claim.ConfidenceLikely, "9"},
			},
		},
		{
			name: "bare unit number and letter alone on a middle line",
			in:   "123 MAIN ST\n9a\nSPRINGFIELD IL 62701",
			want: []reading{
				{"9a", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "#"},
				{"9a", claim.PartSecondaryNumber, claim.ConfidenceLikely, "9A"},
			},
		},
		{
			name: "bare letter and unit number alone on a middle line",
			in:   "123 MAIN ST\nA9\nSPRINGFIELD IL 62701",
			want: []reading{
				{"A9", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "#"},
				{"A9", claim.PartSecondaryNumber, claim.ConfidenceLikely, "A9"},
			},
		},
		{
			// Sharing the line makes it a house number or part of a name.
			name: "bare number sharing its line is not claimed",
			in:   "123 MAIN ST\n9 ELM\nSPRINGFIELD IL 62701",
			want: []reading{},
		},
		{
			// #308: on the first line with two lines below it, the unit is
			// in the Publication 28 style, on the line above the street.
			name: "bare unit number alone on the first line",
			in:   "9\n123 MAIN ST\nSPRINGFIELD IL 62701",
			want: []reading{
				{"9", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "#"},
				{"9", claim.PartSecondaryNumber, claim.ConfidenceLikely, "9"},
			},
		},
		{
			name: "bare letter alone on the first line",
			in:   "c\n123 MAIN ST\nSPRINGFIELD IL 62701",
			want: []reading{
				{"c", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "#"},
				{"c", claim.PartSecondaryNumber, claim.ConfidenceLikely, "C"},
			},
		},
		{
			name: "bare number, hyphen and letter alone on the first line",
			in:   "4-B\n123 MAIN ST\nSPRINGFIELD IL 62701",
			want: []reading{
				{"4-B", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "#"},
				{"4-B", claim.PartSecondaryNumber, claim.ConfidenceLikely, "4-B"},
			},
		},
		{
			name: "bare glued floor alone on the first line",
			in:   "2FL\n123 MAIN ST\nSPRINGFIELD IL 62701",
			want: []reading{
				{"2FL", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "FL"},
				{"2FL", claim.PartSecondaryNumber, claim.ConfidenceLikely, "2"},
			},
		},
		{
			// With one line below it there is no street line and last line
			// for it to sit above.
			name: "bare number alone on the first line of two is not claimed",
			in:   "9\nSPRINGFIELD IL 62701",
			want: []reading{},
		},
		{
			name: "bare number alone on a single line is not claimed",
			in:   "9",
			want: []reading{},
		},
		{
			name: "bare number sharing the first line is not claimed",
			in:   "9 ELM\n123 MAIN ST\nSPRINGFIELD IL 62701",
			want: []reading{},
		},
		{
			name: "bare direction letter alone on the first line is not claimed",
			in:   "W\n123 MAIN ST\nSPRINGFIELD IL 62701",
			want: []reading{},
		},
		{
			name: "bare number alone on the last line is not claimed",
			in:   "123 MAIN ST\nSPRINGFIELD IL\n62701",
			want: []reading{},
		},
		{
			name: "word alone on a middle line is not claimed",
			in:   "123 MAIN ST\nWEST\nSPRINGFIELD IL 62701",
			want: []reading{},
		},
		{
			// #308: a lone letter is the commonest unit after digits.
			name: "bare letter alone on a middle line",
			in:   "123 MAIN ST\nc\nSPRINGFIELD IL 62701",
			want: []reading{
				{"c", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "#"},
				{"c", claim.PartSecondaryNumber, claim.ConfidenceLikely, "C"},
			},
		},
		{
			// Claimed, ordinarystreet would read it as the postdirectional.
			name: "bare direction letter alone on a middle line is not claimed",
			in:   "123 MAIN ST\nE\nSPRINGFIELD IL 62701",
			want: []reading{},
		},
		{
			name: "bare number, hyphen and letter alone on a middle line",
			in:   "123 MAIN ST\n4-b\nSPRINGFIELD IL 62701",
			want: []reading{
				{"4-b", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "#"},
				{"4-b", claim.PartSecondaryNumber, claim.ConfidenceLikely, "4-B"},
			},
		},
		{
			name: "bare letter, hyphen and number alone on a middle line",
			in:   "123 MAIN ST\nB-4\nSPRINGFIELD IL 62701",
			want: []reading{
				{"B-4", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "#"},
				{"B-4", claim.PartSecondaryNumber, claim.ConfidenceLikely, "B-4"},
			},
		},
		{
			// Digits on both sides of the hyphen are a range or a Queens
			// house number, not a unit.
			name: "bare hyphenated digits alone on a middle line are not claimed",
			in:   "123 MAIN ST\n61-20\nSPRINGFIELD IL 62701",
			want: []reading{},
		},
		{
			// A floor written glued names its designator: 2FL is FL 2.
			name: "bare glued floor alone on a middle line",
			in:   "123 MAIN ST\n2fl\nSPRINGFIELD IL 62701",
			want: []reading{
				{"2fl", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "FL"},
				{"2fl", claim.PartSecondaryNumber, claim.ConfidenceLikely, "2"},
			},
		},
		{
			name: "bare glued floor with FLR and a period", // the period is not part of the token
			in:   "123 MAIN ST\n3FLR.\nSPRINGFIELD IL 62701",
			want: []reading{
				{"3FLR", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "FL"},
				{"3FLR", claim.PartSecondaryNumber, claim.ConfidenceLikely, "3"},
			},
		},
		{
			name: "bare glued ordinal floor",
			in:   "123 MAIN ST\n2NDFL\nSPRINGFIELD IL 62701",
			want: []reading{
				{"2NDFL", claim.PartSecondaryDesignator, claim.ConfidenceLikely, "FL"},
				{"2NDFL", claim.PartSecondaryNumber, claim.ConfidenceLikely, "2"},
			},
		},
		{
			// An ordinal alone may be a floor, but nothing on the line says
			// so.
			name: "bare ordinal alone on a middle line is not claimed",
			in:   "123 MAIN ST\n3RD\nSPRINGFIELD IL 62701",
			want: []reading{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tokens := token.Tokenize(tc.in)
			got := flatten(tokens, secondaryunit.Claims(tokens))

			if len(got) != len(tc.want) {
				t.Fatalf("Claims(%q) returned %d readings, want %d: %+v", tc.in, len(got), len(tc.want), got)
			}
			for i, w := range tc.want {
				if got[i] != w {
					t.Errorf("Claims(%q)[%d] = %+v, want %+v", tc.in, i, got[i], w)
				}
			}
		})
	}
}

// The designator and its number are one reading. A parser that could accept
// APT without 4B would hold a reading this package never offered, which is
// what grouping the parts prevents.
func TestNumberedDesignatorIsOneClaim(t *testing.T) {
	tokens := token.Tokenize("APT 4B")
	claims := secondaryunit.Claims(tokens)

	if len(claims) != 1 {
		t.Fatalf("expected one claim covering both tokens, got %+v", claims)
	}
	if len(claims[0].Parts) != 2 {
		t.Fatalf("expected a designator and a number, got %+v", claims[0].Parts)
	}
	if claims[0].Start() != 0 || claims[0].End() != 2 {
		t.Errorf("claim covers [%d,%d), want [0,2)", claims[0].Start(), claims[0].End())
	}
}

func TestGluedHashIsOneClaim(t *testing.T) {
	tokens := token.Tokenize("#234")
	claims := secondaryunit.Claims(tokens)

	if len(claims) != 1 {
		t.Fatalf("expected one claim covering the glued token, got %+v", claims)
	}
	if len(claims[0].Parts) != 2 {
		t.Fatalf("expected a designator and a number, got %+v", claims[0].Parts)
	}
	if claims[0].Start() != 0 || claims[0].End() != 1 {
		t.Errorf("claim covers [%d,%d), want [0,1)", claims[0].Start(), claims[0].End())
	}
	if claims[0].Parts[0].Value != "#" || claims[0].Parts[1].Value != "234" {
		t.Errorf("values = %q %q, want # 234", claims[0].Parts[0].Value, claims[0].Parts[1].Value)
	}
}

// The unnumbered designators are the ones that are ordinary English words —
// FRONT, REAR, SIDE, LOWER — so the pattern that would otherwise vouch for
// them is exactly the one they do not have. Nothing here fixes that; it is a
// reminder that this package's unnumbered claims carry the most risk.
func TestUnnumberedDesignatorStandsAlone(t *testing.T) {
	for _, in := range []string{"BSMT", "LBBY", "REAR", "PH"} {
		t.Run(in, func(t *testing.T) {
			tokens := token.Tokenize(in)
			claims := secondaryunit.Claims(tokens)

			if len(claims) != 1 || len(claims[0].Parts) != 1 {
				t.Fatalf("expected one single part claim, got %+v", claims)
			}
			if claims[0].Parts[0].Part != claim.PartSecondaryDesignator {
				t.Errorf("claimed %v, want a secondary designator", claims[0].Parts[0].Part)
			}
		})
	}
}

// SUITE-209 is the numbered designator reading over one glued token, the same
// shape as #234, and the values are the standard abbreviation and the number.
func TestGluedHyphenIsOneClaim(t *testing.T) {
	tokens := token.Tokenize("SUITE-209")
	claims := secondaryunit.Claims(tokens)

	if len(claims) != 1 || len(claims[0].Parts) != 2 {
		t.Fatalf("expected one designator and number claim, got %+v", claims)
	}
	if claims[0].Start() != 0 || claims[0].End() != 1 {
		t.Errorf("claim covers [%d,%d), want [0,1)", claims[0].Start(), claims[0].End())
	}
	if claims[0].Parts[0].Value != "STE" || claims[0].Parts[1].Value != "209" {
		t.Errorf("values = %q %q, want STE 209", claims[0].Parts[0].Value, claims[0].Parts[1].Value)
	}
}

// A hyphen after something that is not a numbered designator is not a unit.
func TestGluedHyphenNeedsANumberedDesignator(t *testing.T) {
	for _, in := range []string{"61-20", "SUITE-WEST", "REAR-209", "WEST-209"} {
		t.Run(in, func(t *testing.T) {
			if claims := secondaryunit.Claims(token.Tokenize(in)); len(claims) != 0 {
				t.Errorf("expected no claims, got %+v", claims)
			}
		})
	}
}

// TestTrailingClaim is go-projectusat#312: the caller vouches for the street
// ahead of the token, so only the token's shape is judged here.
func TestTrailingClaim(t *testing.T) {
	cases := []struct {
		text, designator, number string
	}{
		{"9", "#", "9"},
		{"9a", "#", "9A"},
		{"C", "#", "C"},
		{"4-B", "#", "4-B"},
		{"2FL", "FL", "2"},
		{"E", "", ""},
		{"61-20", "", ""},
		{"3RD", "", ""},
		{"WEST", "", ""},
	}

	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			got, ok := secondaryunit.TrailingClaim(token.Tokenize("123 MAIN ST "+c.text), 3)
			if ok != (c.designator != "") {
				t.Fatalf("TrailingClaim(%q) ok = %v", c.text, ok)
			}
			if !ok {
				return
			}
			if got.Confidence != claim.ConfidenceLikely || got.Start() != 3 || got.End() != 4 ||
				got.Parts[0].Value != c.designator || got.Parts[1].Value != c.number {
				t.Errorf("TrailingClaim(%q) = %+v, want %s %s at Likely on token 3", c.text, got, c.designator, c.number)
			}
		})
	}
}

// A unit written number first on a line of its own, 2 FL or C BLDG, is the
// designator and its number (#310). Anywhere
// else, or with another word on the line, the pair is not claimed.
func TestNumberFirstUnit(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"number then FL", "123 MAIN ST\n2 FL\nSPRINGFIELD IL 62701", true},
		{"ordinal then FLOOR", "123 MAIN ST\n3RD FLOOR\nSPRINGFIELD IL 62701", true},
		{"on the street line", "123 MAIN ST 2 FL\nSPRINGFIELD IL 62701", false},
		{"number then STE", "123 MAIN ST\n2 STE\nSPRINGFIELD IL 62701", true},
		{"letter then BLDG", "123 MAIN ST\nC BLDG\nSPRINGFIELD IL 62701", true},
		{"ordinal then STE", "123 MAIN ST\n3RD STE\nSPRINGFIELD IL 62701", false},
		{"with another word on the line", "123 MAIN ST\nBLDG 2 FL\nSPRINGFIELD IL 62701", false},
		{"not a designator", "123 MAIN ST\n2 AB\nSPRINGFIELD IL 62701", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tokens := token.Tokenize(tc.in)

			var got bool
			for _, c := range secondaryunit.Claims(tokens) {
				// Number first: the number part sits ahead of the designator part.
				if len(c.Parts) == 2 && c.Parts[0].Part == claim.PartSecondaryNumber &&
					c.Parts[1].Part == claim.PartSecondaryDesignator {
					got = true
				}
			}
			if got != tc.want {
				t.Errorf("Claims(%q) offers a number-first unit = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

// A line that might be a unit is claimed whole when an address type asks for it
// (#310): the designator, or #, and the other words as its number.
func TestLineClaim(t *testing.T) {
	cases := []struct {
		in         string
		designator string
		number     string
	}{
		{"12 D", "#", "12 D"},
		{"2 STE", "STE", "2"},
		{"C BLDG", "BLDG", "C"},
		{"WEST BLDG", "BLDG", "WEST"},
		{"BLDG C 2", "BLDG", "C 2"},
		{"W GATE", "#", "W GATE"},
		{"3RD", "#", "3RD"},
		{"9A9", "#", "9A9"},
		{"A9A", "#", "A9A"},
		{"E", "#", "E"},
		{"AA", "#", "AA"},
		{"BLDG BB", "BLDG", "BB"},
		{"WEST DOOR", "", ""}, // eight characters
		{"PVT", "", ""},       // nothing like a unit number
		{"STE", "", ""},       // no number
		{"1 A B", "", ""},     // three words
		{"STE 2 FL", "", ""},  // two designators
		{"A STE 2", "", ""},   // designator in the middle
		{"12\nD", "", ""},     // two lines
	}

	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			tokens := token.Tokenize(tc.in)

			var designator, number string
			c, ok := secondaryunit.LineClaim(tokens, 0, len(tokens))
			for _, p := range c.Parts {
				switch p.Part {
				case claim.PartSecondaryDesignator:
					designator = p.Value
				case claim.PartSecondaryNumber:
					number = p.Value
				}
			}
			if ok != (tc.number != "") || designator != tc.designator || number != tc.number {
				t.Errorf("LineClaim(%q) = %q %q %v, want %q %q", tc.in, designator, number, ok, tc.designator, tc.number)
			}
			if ok && c.Length() != len(tokens) {
				t.Errorf("LineClaim(%q) covers %d tokens, want %d", tc.in, c.Length(), len(tokens))
			}
		})
	}
}
