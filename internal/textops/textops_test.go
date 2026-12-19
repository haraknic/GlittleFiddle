package textops

import "testing"

func TestApplyOperations(t *testing.T) {
	cases := []struct{ op, in, val, want string }{{"trim", " a \n b ", "", "a\nb"}, {"dedupe", "a\nb\na", "", "a\nb"}, {"sort", "file10\nfile2\nfile1", "", "file1\nfile2\nfile10"}, {"filter", "abc\n123\na1", "^[a-z]+$", "abc"}, {"mask", "abcde", "2", "***de"}, {"clean", "a\u200bb\ufeff", "", "ab"}}
	for _, c := range cases {
		got, err := Apply(c.in, c.op, c.val)
		if err != nil || got != c.want {
			t.Errorf("%s got %q err %v; want %q", c.op, got, err, c.want)
		}
	}
}
func TestPipelineSkipsDisabledAndReports(t *testing.T) {
	got, stats, err := RunPipeline(" a\na", []Step{{"trim", "", true}, {"dedupe", "", false}})
	if err != nil || got != "a\na" || len(stats) != 1 {
		t.Fatalf("%q %#v %v", got, stats, err)
	}
}
func TestExtendedOperations(t *testing.T) {
	cases := []struct{ op, in, val, want string }{{"pad", "a\nlong", "5|_", "a____\nlong_"}, {"truncate", "longword\nx", "4|…", "long…\nx"}, {"columns", "a:b:c\nx:y:z", ":|0,2", "a:c\nx:z"}, {"template", "cat\ndog", "{n}. {line}", "1. cat\n2. dog"}, {"transpose", "a,b\nc,d", ",", "a,c\nb,d"}, {"line-chunks", "a\nb\nc", "2", "a\nb\n\nc"}, {"frequency", "a a b", "words|2", "2\ta\n1\tb"}, {"set-common", "a\nb\nc", "b\nc\nd", "b\nc"}, {"compare", "a\nb", "a\nc", "  a\n- b\n+ c"}}
	for _, tc := range cases {
		got, err := Apply(tc.in, tc.op, tc.val)
		if err != nil || got != tc.want {
			t.Errorf("%s got %q, err %v, want %q", tc.op, got, err, tc.want)
		}
	}
}
func TestEscapeRoundTrip(t *testing.T) {
	in := "a\nb\t\"c\\"
	escaped, err := Apply(in, "escape", "")
	if err != nil {
		t.Fatal(err)
	}
	actual, err := Apply(escaped, "unescape", "")
	if err != nil || actual != in {
		t.Fatalf("round trip got %q err %v", actual, err)
	}
}
func TestSampleModes(t *testing.T) {
	got, err := Apply("1\n2\n3\n4", "sample", "every|2")
	if err != nil || got != "2\n4" {
		t.Fatalf("%q %v", got, err)
	}
}
func TestFuzzySearchAndUnicodeInspection(t *testing.T) {
	got, err := Apply("harbor\nharbour\ncompletely different", "fuzzy-filter", "0.8|harbor")
	if err != nil || got != "harbor\nharbour" {
		t.Fatalf("fuzzy result %q err %v", got, err)
	}
	inspection, err := Apply("Aé", "inspect", "")
	if err != nil || inspection != "\"A\"\tU+0041\t41\n\"é\"\tU+00E9\tC3 A9" {
		t.Fatalf("inspection %q err %v", inspection, err)
	}
}

func TestUnicodeNormalization(t *testing.T) {
	got, err := Apply("cafe\u0301", "normalize", "")
	if err != nil || got != "café" {
		t.Fatalf("NFC %q err %v", got, err)
	}
	got, err = Apply("café", "remove-accents", "")
	if err != nil || got != "cafe" {
		t.Fatalf("accent removal %q err %v", got, err)
	}
}
