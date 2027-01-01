package parsertest

import (
	"github.com/poetic-systems/go-projectusat/pkg/address"
	"github.com/poetic-systems/go-projectusat/pkg/addresstypes/ordinarystreet"
)

// OursCases are hard cases the address stack found on its own, rather than
// transcribed from the standard: addresses whose comma placement or
// abbreviation puts two real readings within one edit of each other, so a
// parser that gets the wrong one silently misroutes a patient instead of
// erroring. They come from addressparsers#17, and from the probes that
// measured it — internal/probe/pairs_probe.go and
// internal/probe/commapairs_probe.go on addressparsers' ap17-slice2 branch
// (addressparsers#22) — which inspected parsed fields or comma-agreement
// rather than asserting a Normalize return value; Want below states each as
// what Normalize should return, so it fits this corpus's model. amadsen
// reviewed each of these cases on go-projectusat#112 and settled the ones
// that were open; a case whose Want is still empty is honestly unsettled,
// not an oversight — see Case's doc comment.
var OursCases = []Case{
	// Whether WEST belongs to the street (postdirectional) or the city.
	// Both readings name a real Florida city, so getting this wrong doesn't
	// error, it silently sends the address to the other one. Unlike the
	// NORTH PARK / PAUL pair below, the data does not discriminate here —
	// PALM BEACH and WEST PALM BEACH are both real cities — so the comma
	// still decides.
	{
		Source: "ours",
		Note:   "addressparsers#17: WEST before the comma is the street's postdirectional, not the city",
		Input:  "123 MAIN ST WEST, PALM BEACH, FL",
		Want:   "123 MAIN ST W\nPALM BEACH FL",
	},
	{
		Source: "ours",
		Note:   "addressparsers#17: WEST after the comma is the start of the city WEST PALM BEACH",
		Input:  "123 MAIN ST, WEST PALM BEACH, FL",
		Want:   "123 MAIN ST\nWEST PALM BEACH FL",
	},
	{
		Source: "ours",
		Note:   "addressparsers#17: 9200 S, WEST JORDAN written unambiguously is a fixed point",
		Input:  "3253 W 9200 S, WEST JORDAN, UT",
		Want:   "3253 W 9200 S\nWEST JORDAN UT",
	},
	// amadsen on go-projectusat#112: what this test set should not replace
	// is these two delimiter-free variants, which have no comma anywhere to
	// mark the street/city boundary. Measured on addressparsers main at
	// 0957bbb (go-projectusat 9427c72, zipcity 9d0ac0f) on 2026-09-22,
	// through goprojectusat.Normalize with
	// parse.New(parse.Options{UseReferenceData: true}) and
	// WithContentNormalization(): "3253 W 9200 S WEST JORDAN UT" returns
	// "3253 WEST 9200 SOUTH\nWEST JORDAN UT", while "3253 WEST 9200 SOUTH
	// WEST JORDAN UT" returns "3253 W 9200 S\nWEST JORDAN UT". With no
	// delimiter the two legal spellings of one address cross over and
	// produce two different strings for the street line — one address, two
	// hashes.
	{
		Source: "ours",
		Note:   "addressparsers#17: W 9200 S spelling with no delimiter before WEST JORDAN",
		Input:  "3253 W 9200 S WEST JORDAN UT",
		Want:   "3253 W 9200 S\nWEST JORDAN UT",
	},
	{
		Source: "ours",
		Note:   "addressparsers#17: WEST 9200 SOUTH spelling with no delimiter before WEST JORDAN",
		Input:  "3253 WEST 9200 SOUTH WEST JORDAN UT",
		Want:   "3253 W 9200 S\nWEST JORDAN UT",
	},
	// Whether E ST is the alphabet street E with a suffix, or EAST ST is a
	// directional street name. Both are real and common. amadsen on
	// go-projectusat#112 settles the rule: a valid directional street name
	// stays written out, a valid alphabetic street name stays the letter,
	// and only data saying the supplied reading is not real while the
	// alternative is may switch one to the other. go-projectusat#110 is
	// where that data-driven promotion gets built, not the reason the
	// expectation is unknown. A last line is supplied because the parser
	// admits no address type without one, and E ST NW is real in DC.
	// Measured today, EAST ST returns "123 E STREET\nWASHINGTON DC
	// 20001", which is neither reading: EAST taken as a predirectional
	// and abbreviated, ST taken as the name and spelled out. It is
	// expected to fail until the street window lands.
	{
		Source: "ours",
		Note:   "addressparsers#17: the alphabet street E keeps its own form",
		Input:  "123 E ST\nWASHINGTON DC 20001",
		Want:   "123 E ST\nWASHINGTON DC 20001",
	},
	{
		Source: "ours",
		Note:   "addressparsers#17: EAST ST is a directional street name and stays written out",
		Input:  "123 EAST ST\nWASHINGTON DC 20001",
		Want:   "123 EAST ST\nWASHINGTON DC 20001",
	},
	// Whether ST belongs to the street (NORTH PARK ST, city PAUL) or the
	// city (NORTH PARK, city ST PAUL). amadsen on go-projectusat#112,
	// quoting addressparsers#17's rule back at us: a last-line reading whose
	// city zipcity has seen beats one it has not. Minnesota has never had a
	// place called PAUL while ST PAUL is a real Minnesota city, so the data
	// discriminates, and the comma after ST in the marked form reads as a
	// likely typo or OCR error that should be overridden — both forms
	// resolve to the same city. Per
	// https://pe.usps.com/text/pub28/28c2_008.htm, city names are spelled
	// in their entirety, so the city renders SAINT PAUL, not ST PAUL. The
	// street half still rests on addressparsers#24 (whether NORTH PARK
	// decomposes into a directional plus a suffix) and on the rule settled
	// above for EAST ST — a valid directional street name stays written
	// out — which is why NORTH PARK is written out here rather than
	// abbreviated to N PARK. Measured today: the comma'd form returns
	// "123 N PARK ST\nPAUL MN" and the unmarked form returns "123 NORTH
	// PARK\nST PAUL MN"; both are expected to fail until step 2
	// (addressparsers#17) and the street window land.
	{
		Source: "ours",
		Note:   "addressparsers#19: the comma in NORTH PARK ST, PAUL reads as a typo or OCR error once the data shows MN has no city PAUL, only SAINT PAUL",
		Input:  "123 NORTH PARK ST, PAUL, MN",
		Want:   "123 NORTH PARK\nSAINT PAUL MN",
	},
	{
		Source: "ours",
		Note:   "addressparsers#19: ST PAUL renders SAINT PAUL per USPS Pub 28 (spell city names in their entirety)",
		Input:  "123 NORTH PARK, ST PAUL, MN",
		Want:   "123 NORTH PARK\nSAINT PAUL MN",
	},
	// The standard prints 585 AVE FD ROOSEVELT as a Correct Form (p. 26), so
	// pinning Want to AVENIDA here means this library is not a fixed point of
	// the standard's own example — see NormalizeStreetLine's doc comment,
	// pkg/addresstypes/puertorico/streetline.go, and go-projectusat#117 where
	// Aaron ruled AVE spells out. amadsen on go-projectusat#120 pinned it
	// anyway: we chose a stable, distinct name, and zipcity's TIGER index
	// carries AVENIDA, so the spelled-out form is the one that can be
	// corroborated at all — a street this library emitted as AVE could never
	// match that index entry. His caveat: under matching semantics we might
	// choose a more forgiving normalization instead. This row pins the
	// normalizer's answer, not a matcher's.
	{
		Source: "ours",
		Note:   "go-projectusat#120: the standard's own 585 AVE FD ROOSEVELT (p. 26) pinned to the AVENIDA spelling rather than left a fixed point",
		Input:  "585 AVE FD ROOSEVELT\nSAN JUAN PR 00907",
		Want:   "585 AVENIDA FD ROOSEVELT\nSAN JUAN PR 00907",
	},
	{
		Source: "ours",
		Note:   "go-projectusat#190: a suite number as a prefix after a business name",
		Input:  "ACME SUITE 3200 152 South Tech Dr\nPhoenix, Arizona 85001",
		Want:   "ACME\n152 S TECH DR STE 3200\nPHOENIX AZ 85001",
	},
	{
		Source: "ours",
		Note:   "go-projectusat#191: multiple secondary designators in a prefix position",
		Input:  "BLDG 4 STE 200 1403 MAIN ST OGDEN UT 84401",
		Want:   "1403 MAIN ST BLDG 4 STE 200\nOGDEN UT 84401",
	},
	{
		Source: "ours",
		Note:   "go-projectusat#190: a suite number as a prefix after a business name that starts with a number",
		Input:  "84 LUMBER SUITE 3200 152 South Tech Dr\nPhoenix, Arizona 85001",
		Want:   "84 LUMBER\n152 S TECH DR STE 3200\nPHOENIX AZ 85001",
	},
	{
		Source: "ours",
		Note:   "go-projectusat#191: multiple secondary designators in a prefix position after a business name that starts with a number",
		Input:  "84 LUMBER BLDG 4 STE 200 1403 MAIN ST OGDEN UT 84401",
		Want:   "84 LUMBER\n1403 MAIN ST BLDG 4 STE 200\nOGDEN UT 84401",
	},
	{
		Source: "ours",
		Note:   "go-projectusat#110: NEBRASKA written out stays NEBRASKA",
		Input:  "123 NEBRASKA AVE, PORTLAND, OR 97201",
		Want:   "123 NEBRASKA AVE\nPORTLAND OR 97201",
	},
	{
		Source: "ours",
		Note:   "go-projectusat#110: NORTHEAST written out stays NORTHEAST (Aaron's counterexample)",
		Input:  "841 Northeast Ave, Tallmadge, OH 44278",
		Want:   "841 NORTHEAST AVE\nTALLMADGE OH 44278",
	},
	{
		Source: "ours",
		Note:   "last-line-only address",
		Input:  "Ogden, UT 84401",
		Want:   "OGDEN UT 84401",
	},
	{
		Source: "ours",
		Note:   "single-line-only POST OFFICE BOX address with 5-digit box",
		Input:  "POST OFFICE BOX 84401",
		Want:   "PO BOX 84401",
	},
	{
		Source: "ours",
		Note:   "single-line-only PO BOX address with 5-digit box",
		Input:  "PO BOX 84401",
		Want:   "PO BOX 84401",
	},
	{
		Source: "ours",
		Note:   "single-line-only POST OFFICE address with 5-digit box",
		Input:  "POB 84401",
		Want:   "PO BOX 84401",
	},
	// go-projectusat#222 stage 2: the street window slid past a number and a
	// directional whenever the ZIP held the street without the directional,
	// reading 324 W ELM ST as a firm "324 W" ahead of ELM ST.
	{
		Source:     "ours",
		Note:       "go-projectusat#222: a street the data holds does not take the number and directional for a firm name",
		Input:      "324 W ELM ST OSKALOOSA KS 66066",
		Want:       "324 W ELM ST\nOSKALOOSA KS 66066",
		WantFields: &address.Address{Type: &ordinarystreet.OrdinaryStreetAddress{}, PrimaryNumber: "324", Predirectional: "W", StreetName: "ELM", StreetSuffix: "ST", City: "OSKALOOSA", Region: "KS", Postal: "66066"},
	},
	{
		Source: "ours",
		Note:   "go-projectusat#222: the same with a state name for the street",
		Input:  "134 N FRONT ST SENATOBIA MS 38668",
		Want:   "134 N FRONT ST\nSENATOBIA MS 38668",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "15275 Via De La Valle, Del Mar, CA 92014",
		Want:   "15275 VIA DE LA VALLE\nDEL MAR CA 92014",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "15275 Via De La Valle Del Mar CA 92014",
		Want:   "15275 VIA DE LA VALLE\nDEL MAR CA 92014",
	},
	// 7297 Via Colina, La Mesa, CA 91941
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "7297 Via Colina, La Mesa, CA 91941",
		Want:   "7297 VIA COLINA\nLA MESA CA 91941",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "7297 Via Colina La Mesa CA 91941",
		Want:   "7297 VIA COLINA\nLA MESA CA 91941",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "7297 VIA COLINA\nLA MESA CA 91941",
		Want:   "7297 VIA COLINA\nLA MESA CA 91941",
	},
	// 2638 Via Toscana, Chula Vista, CA 91910
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "2638 Via Toscana, Chula Vista, CA 91910",
		Want:   "2638 VIA TOSCANA\nCHULA VISTA CA 91910",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "2638 Via Toscana Chula Vista CA 91910",
		Want:   "2638 VIA TOSCANA\nCHULA VISTA CA 91910",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "2638 VIA TOSCANA\nCHULA VISTA CA 91910",
		Want:   "2638 VIA TOSCANA\nCHULA VISTA CA 91910",
	},
	// 523 Via Esperanza, Santa Barbara, CA 93110
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "523 Via Esperanza, Santa Barbara, CA 93110",
		Want:   "523 VIA ESPERANZA\nSANTA BARBARA CA 93110",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "523 Vía Esperanza Santa Barbara CA 93110",
		Want:   "523 VÍA ESPERANZA\nSANTA BARBARA CA 93110",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "523 VIA ESPERANZA\nSANTA BARBARA CA 93110",
		Want:   "523 VIA ESPERANZA\nSANTA BARBARA CA 93110",
	},
	// 4665 Vía Del Los Grande, San Jose, CA 95120
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "4665 Vía Del Los Grande, San Jose, CA 95120",
		Want:   "4665 VÍA DEL LOS GRANDE\nSAN JOSE CA 95120",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "4665 Vía Del Los Grande\nSan Jose, CA 95120",
		Want:   "4665 VÍA DEL LOS GRANDE\nSAN JOSE CA 95120",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "4665 VIA DEL LOS GRANDE\nSAN JOSE CA 95120",
		Want:   "4665 VIA DEL LOS GRANDE\nSAN JOSE CA 95120",
	},
	// 3701 Via Del Maricale, Rancho Mirage, CA 92270
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "3701 Via Del Maricale, Rancho Mirage, CA 92270",
		Want:   "3701 VIA DEL MARICALE\nRANCHO MIRAGE CA 92270",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "3701 Via Del Maricale Rancho Mirage, CA 92270",
		Want:   "3701 VIA DEL MARICALE\nRANCHO MIRAGE CA 92270",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "3701 VIA DEL MARICALE RANCHO MIRAGE CA 92270",
		Want:   "3701 VIA DEL MARICALE\nRANCHO MIRAGE CA 92270",
	},
	// 3123 Via Del Coronado, San Jose, CA 95132
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "3123 Via Del Coronado, San Jose, CA 95132",
		Want:   "3123 VIA DEL CORONADO\nSAN JOSE CA 95132",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "3123 Via Del Coronado San Jose CA 95132",
		Want:   "3123 VIA DEL CORONADO\nSAN JOSE CA 95132",
	},
	{
		Source: "ours",
		Note:   "Via leading a Spanish street name is just VIA, not VIADUCT",
		Input:  "3123 VIA DEL CORONADO\nSAN JOSE CA 95132",
		Want:   "3123 VIA DEL CORONADO\nSAN JOSE CA 95132",
	},
	// Viaduct Ave
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "215 Viaduct Ave, Downingtown, PA 19335",
		Want:   "215 VIADUCT AVE\nDOWNINGTOWN PA 19335",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "215 Viaduct Ave Downingtown PA 19335",
		Want:   "215 VIADUCT AVE\nDOWNINGTOWN PA 19335",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "215 VIA AVE DOWNINGTOWN, PA 19335",
		Want:   "215 VIADUCT AVE\nDOWNINGTOWN PA 19335",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "215 VIADUCT AVE DOWNINGTOWN PA 19335",
		Want:   "215 VIADUCT AVE\nDOWNINGTOWN PA 19335",
	},
	// 5157 Viaduct Ave, Baltimore, MD 21227
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "5157 Viaduct Ave, Baltimore, MD 21227",
		Want:   "5157 VIADUCT AVE\nBALTIMORE MD 21227",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "5157 Viaduct Ave Baltimore MD 21227",
		Want:   "5157 VIADUCT AVE\nBALTIMORE MD 21227",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "5157 VIA AVE BALTIMORE MD 21227",
		Want:   "5157 VIADUCT AVE\nBALTIMORE MD 21227",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "5157 VIADUCT AVE BALTIMORE MD 21227",
		Want:   "5157 VIADUCT AVE\nBALTIMORE MD 21227",
	},
	// 6324 Viaduct Rd, Dane, WI 53529
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "6324 Viaduct Rd, Dane, WI 53529",
		Want:   "6324 VIADUCT RD\nDANE WI 53529",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "6324 Viaduct Rd Dane WI 53529",
		Want:   "6324 VIADUCT RD\nDANE WI 53529",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "6324 Via Rd Dane WI 53529",
		Want:   "6324 VIADUCT RD\nDANE WI 53529",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "6324 VIADUCT RD DANE WI 53529",
		Want:   "6324 VIADUCT RD\nDANE WI 53529",
	},
	// 354 Viaduct Rd, Mt Jewett, PA 16740
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "354 Viaduct Rd, Mt Jewett, PA 16740",
		Want:   "354 VIADUCT RD\nMOUNT JEWETT PA 16740",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "354 Viaduct Rd Mt Jewett, PA 16740",
		Want:   "354 VIADUCT RD\nMOUNT JEWETT PA 16740",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "354 VIA RD MT JEWETT PA 16740",
		Want:   "354 VIADUCT RD\nMOUNT JEWETT PA 16740",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "354 VIADUCT RD MT JEWETT PA 16740",
		Want:   "354 VIADUCT RD\nMOUNT JEWETT PA 16740",
	},
	// 23 Viaduct St, Susquehanna, PA 18847
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "23 Viaduct St, Susquehanna, PA 18847",
		Want:   "23 VIADUCT ST\nSUSQUEHANNA PA 18847",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "23 Viaduct St Susquehanna PA 18847",
		Want:   "23 VIADUCT ST\nSUSQUEHANNA PA 18847",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "23 Via St, Susquehanna, PA 18847",
		Want:   "23 VIADUCT ST\nSUSQUEHANNA PA 18847",
	},
	{
		Source: "ours",
		Note:   "Via in an English street name is VIADUCT",
		Input:  "23 VIADUCT ST SUSQUEHANNA PA 18847",
		Want:   "23 VIADUCT ST\nSUSQUEHANNA PA 18847",
	},
	{
		Source: "ours",
		Note:   "a lone letter on its own line under the street is an unnamed unit (go-projectusat#308)",
		Input:  "123 MAIN ST\nC\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # C\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a lone number on its own line under the street is an unnamed unit (go-projectusat#308)",
		Input:  "123 MAIN ST\n9\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a hyphenated unit on its own line under the street keeps its hyphen (go-projectusat#308)",
		Input:  "123 MAIN ST\n4-B\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # 4-B\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a hyphenated unit on its own line under the street keeps its hyphen (go-projectusat#308)",
		Input:  "123 MAIN ST\nB-4\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # B-4\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a glued floor on its own line under the street is FL n (go-projectusat#308)",
		Input:  "123 MAIN ST\n2FL\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST FL 2\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "any numbered designator written after its number on its own line below the street is read as it is before it (go-projectusat#310)",
		Input:  "123 MAIN ST\nC BLDG\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST BLDG C\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a lone number on its own line above the street, Pub 28 style, is an unnamed unit (go-projectusat#308)",
		Input:  "9\n123 MAIN ST\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a lone letter on its own line above the street, Pub 28 style, is an unnamed unit (go-projectusat#308)",
		Input:  "C\n123 MAIN ST\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # C\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a glued floor on its own line above the street, Pub 28 style, is FL n (go-projectusat#308)",
		Input:  "2FL\n123 MAIN ST\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST FL 2\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a lone number after the street suffix is an unnamed unit (go-projectusat#312)",
		Input:  "123 MAIN ST 9, SPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a lone number after the street suffix and a comma is an unnamed unit (go-projectusat#312)",
		Input:  "123 MAIN ST, 9, SPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a number the street data holds in the street name stays in it (go-projectusat#312)",
		Input:  "123 FIRE LANE 9, LOVELL, ME 04051",
		Want:   "123 FIRE LANE 9\nLOVELL ME 04051",
	},
	{
		Source: "ours",
		Note:   "an unrecognized word alone below the street line is left over, not the street (go-projectusat#310)",
		Input:  "123 MAIN ST\nPVT\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a lone direction letter below the street line is a unit, not the street or its postdirectional (go-projectusat#310)",
		Input:  "123 MAIN ST\nN\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # N\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a floor written number first on its own line below the street is FL n (go-projectusat#310)",
		Input:  "123 MAIN ST\n2 FL\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST FL 2\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a number and letter on their own line below the street are a unit, not a second street (go-projectusat#310)",
		Input:  "123 MAIN ST\n12 D\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # 12 D\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a short line below the street with a unit-like word is a unit (go-projectusat#310)",
		Input:  "123 MAIN ST\nW GATE\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # W GATE\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a designator written after a word on its own line below the street is that unit (go-projectusat#310)",
		Input:  "123 MAIN ST\nWEST BLDG\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST BLDG WEST\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a bare ordinal below the street line is a unit (go-projectusat#310)",
		Input:  "123 MAIN ST\n3RD\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # 3RD\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a digit-letter-digit token below the street line is a unit (go-projectusat#310)",
		Input:  "123 MAIN ST\n9A9\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # 9A9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a letter-digit-letter token below the street line is a unit (go-projectusat#310)",
		Input:  "123 MAIN ST\nA9A\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST # A9A\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a business name that opens on a number keeps the short street line below it (go-projectusat#310)",
		Input:  "7 ELEVEN\n9 ELM\nSPRINGFIELD, IL 62701",
		Want:   "7 ELEVEN\n9 ELM\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a cross street below a suffixed street is not read as a unit (go-projectusat#310)",
		Input:  "123 MAIN ST\n3RD ST\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a unit above a street line that ends in a unit follows it, and the street keeps its name (go-projectusat#311)",
		Input:  "APT 9\n123 MAIN ST APT 4\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST APT 4 APT 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a building above a street line that ends in a suite follows the suite (go-projectusat#311)",
		Input:  "BLDG 6\n123 MAIN ST STE 100\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST STE 100 BLDG 6\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a bare number above a street line that ends in a unit is not a unit, and stays above (go-projectusat#311)",
		Input:  "9\n123 MAIN ST APT 4\nSPRINGFIELD, IL 62701",
		Want:   "9\n123 MAIN ST APT 4\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a written #9 above a street line that ends in a unit is still the mailbox (go-projectusat#311)",
		Input:  "#9\n123 MAIN ST APT 4\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST APT 4 PMB 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a bare number above a street line that ends in several units is not a unit, and stays above (go-projectusat#311)",
		Input:  "9\n123 MAIN ST BLDG 6 STE 100\nSPRINGFIELD, IL 62701",
		Want:   "9\n123 MAIN ST BLDG 6 STE 100\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a unit above a highway that ends in a unit follows it (go-projectusat#311)",
		Input:  "APT 9\n123 HIGHWAY 9 LOT 4\nSPRINGFIELD, IL 62701",
		Want:   "123 HIGHWAY 9 LOT 4 APT 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a unit above a highway numbered with a pound sign leaves the pound sign in the name (go-projectusat#311)",
		Input:  "APT 9\n123 HIGHWAY 9 # 4\nSPRINGFIELD, IL 62701",
		Want:   "123 HIGHWAY 9 # 4 APT 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a unit above the street that repeats the street line's unit is written once (go-projectusat#311)",
		Input:  "APT 4\n123 MAIN ST APT 4\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST APT 4\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "units of one type with different numbers are both kept (go-projectusat#311)",
		Input:  "APT 4\n123 MAIN ST APT 5\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST APT 5 APT 4\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "units of different types with one number are both kept (go-projectusat#311)",
		Input:  "STE 4\n123 MAIN ST APT 4\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST APT 4 STE 4\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a unit above the street that repeats one of several is written once, in the street line's order (go-projectusat#311)",
		Input:  "APT 4\n123 MAIN ST BLDG 6 APT 4\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST BLDG 6 APT 4\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a unit repeated on the street line is written once (go-projectusat#311)",
		Input:  "123 MAIN ST APT 4 APT 4\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST APT 4\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a private mailbox above the street that repeats the street line's is written once (go-projectusat#311)",
		Input:  "PMB 9\n123 MAIN ST PMB 9\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST PMB 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "a private mailbox above the street that repeats the one after a unit is written once (go-projectusat#311)",
		Input:  "PMB 9\n123 MAIN ST APT 4 PMB 9\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST APT 4 PMB 9\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "two units on their own lines above the street are both kept, in written order (go-projectusat#322)",
		Input:  "BLDG 6\nSTE 100\n123 MAIN ST\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST BLDG 6 STE 100\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "two units on their own lines below the street are both kept, in written order (go-projectusat#322)",
		Input:  "123 MAIN ST\nBLDG 6\nSTE 100\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST BLDG 6 STE 100\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "two units on one line below the street are both kept (go-projectusat#322)",
		Input:  "123 MAIN ST\nBLDG 6 STE 100\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST BLDG 6 STE 100\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "two units on one line above the street are units, not a business name (go-projectusat#322)",
		Input:  "BLDG 6 STE 100\n123 MAIN ST\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST BLDG 6 STE 100\nSPRINGFIELD IL 62701",
	},
	{
		Source: "ours",
		Note:   "units on their own lines above the street follow the street line's unit (go-projectusat#322)",
		Input:  "BLDG 6\nSTE 100\n123 MAIN ST APT 4\nSPRINGFIELD, IL 62701",
		Want:   "123 MAIN ST APT 4 BLDG 6 STE 100\nSPRINGFIELD IL 62701",
	},
}
