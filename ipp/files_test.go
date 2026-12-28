package ipp

import "testing"

func TestSanitizeName(t *testing.T) {
	tests := map[string]string{
		"My Blog Post":                         "My-Blog-Post",
		"bridges, cables, christmas, whatever": "bridges-cables-christmas-whatever",
		"What's new - 2.0?":                    "Whats-new-2.0",
		"a/b\\c:d*e?f\"g<h>i|j":                "a-b-c-d-e-f-g-h-i-j",
		"line\nbreak\r\nhere":                  "line-break-here",
		"  trimmed  ":                          "trimmed",
		"../.hidden":                           "hidden",
		"Café Ünïcode":                         "Café-Ünïcode",
		",,,":                                  "",
		"":                                     "",
	}
	for in, want := range tests {
		if got := sanitizeName(in); got != want {
			t.Errorf("sanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFileName(t *testing.T) {
	a, b := fileName("x", ".epub"), fileName("x", ".epub")
	if a == b {
		t.Errorf("names are not unique: %s", a)
	}
}
