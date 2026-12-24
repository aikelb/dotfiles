package money

import "testing"

func check(t *testing.T, cases map[string]int64) {
	t.Helper()
	for in, want := range cases {
		if got, err := ParseEUR(in); err != nil || got != want {
			t.Errorf("%q: %d %v, want %d", in, got, err, want)
		}
	}
}

func bad(t *testing.T, cases ...string) {
	t.Helper()
	for _, in := range cases {
		if got, err := ParseEUR(in); err == nil {
			t.Errorf("%q: %d without an error", in, got)
		}
	}
}

func TestPlain(t *testing.T) {
	check(t, map[string]int64{"12": 1200, "1234,56": 123456, "0,05": 5, "3,5": 350, "007": 700})
}
func TestDots(t *testing.T) {
	check(t, map[string]int64{"1.234,56": 123456, "12.345.678": 1234567800, "123.456,7": 12345670})
}
func TestSign(t *testing.T) {
	check(t, map[string]int64{"-3,50": -350, "-0,05": -5, "-0,00": 0, " -1.000 ": -100000})
}
func TestSymbol(t *testing.T) {
	check(t, map[string]int64{"12€": 1200, "12,5 €": 1250, "12\u00a0€ ": 1200, "12\u202f€": 1200})
}
func TestBadDots(t *testing.T) {
	bad(t, "1.23", "1234.567", ".500", "1..234", "1.234.56", "1.2345", "1.234,5.6")
}
func TestBadComma(t *testing.T) { bad(t, "3,", ",50", "3,555", "1,2,3", "3,5a") }
func TestBadRest(t *testing.T) {
	bad(t, "", " ", "€", "-", "--1", "- 1", "+1", "€12", "12€€", "12 € €", "1 234", "1e3", "12-", "٣", "12\n3")
}
func TestLimits(t *testing.T) {
	check(t, map[string]int64{"92.233.720.368.547.758,07": 9223372036854775807, "-92233720368547758,08": -9223372036854775808})
	bad(t, "92.233.720.368.547.758,08", "99999999999999999999", "-92233720368547758,09")
}
