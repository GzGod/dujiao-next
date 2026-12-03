package logger

import "testing"

func TestMaskReference(t *testing.T) {
	for input, want := range map[string]string{" ": "", "123": "***", "1234567890": "***", " 12345678901 ": "123456...8901"} {
		if got := MaskReference(input); got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}
