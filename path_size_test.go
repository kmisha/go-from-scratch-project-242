package code

import "testing"

func TestGetPathSize(t *testing.T) {
	for _, tc := range []struct {
		path           string
		recursive, all bool
		want           string
	}{
		{"testdata/test.txt", false, false, "6B"},
		{"testdata", false, false, "6B"},
		{"testdata", false, true, "7B"},
		{"testdata", true, false, "8B"},
		{"testdata", true, true, "9B"},
	} {
		got, err := GetPathSize(tc.path, tc.recursive, false, tc.all)
		if err != nil || got != tc.want {
			t.Errorf("%+v: got %q, error %v", tc, got, err)
		}
	}
}

func TestHumanSize(t *testing.T) {
	for n, want := range map[int64]string{0: "0B", 123: "123B", 1024: "1.0KB", 1234567: "1.2MB", 1 << 60: "1.0EB"} {
		if got := HumanSize(n); got != want {
			t.Errorf("%d: got %s, want %s", n, got, want)
		}
	}
}
