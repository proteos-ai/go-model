package common

import "testing"

func TestNormalizeLocale(t *testing.T) {
	cases := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{raw: "", want: ""},
		{raw: "de", want: "de"},
		{raw: " de-CH ", want: "de-CH"},
		{raw: "DE-de", want: "de-DE"},
		{raw: "pt_BR", want: "pt-BR"},
		{raw: "zh-hant", want: "zh-Hant"},
		{raw: "en-US-x-private", want: "en-US-x-private"},
		{raw: "en-US-x-abcdefgh-abcdefgh-abcdefgh", want: "en-US-x-abcdefgh-abcdefgh-abcdefgh"},
		{raw: "en-US-x-abcdefgh-abcdefgh-abcdefgh-ab", wantErr: true},
		{raw: "x-klingon", wantErr: true},
		{raw: "und", wantErr: true},
		{raw: "und-DE", wantErr: true},
		{raw: "not a tag", wantErr: true},
		{raw: "123", wantErr: true},
	}
	for _, testCase := range cases {
		got, err := NormalizeLocale(testCase.raw)
		if testCase.wantErr {
			if err == nil {
				t.Errorf("NormalizeLocale(%q) = %q, want error", testCase.raw, got)
			}
			continue
		}
		if err != nil || got != testCase.want {
			t.Errorf("NormalizeLocale(%q) = %q, %v; want %q", testCase.raw, got, err, testCase.want)
		}
	}
}
