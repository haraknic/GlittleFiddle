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
