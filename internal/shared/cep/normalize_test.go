package cep

import "testing"

func TestNormalize_ValidFormats(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain", input: "32450000", want: "32450000"},
		{name: "dotted", input: "32.450-000", want: "32450000"},
		{name: "dashed", input: "32450-000", want: "32450000"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := Normalize(testCase.input)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if got != testCase.want {
				t.Fatalf("Expected %s, got %s", testCase.want, got)
			}
		})
	}
}

func TestNormalize_InvalidFormat(t *testing.T) {
	t.Parallel()

	invalidCEPs := []string{"", "123", "abc", "1234-567", "12.3456-78", "123456789"}

	for _, invalidCEP := range invalidCEPs {
		invalidCEP := invalidCEP
		t.Run(invalidCEP, func(t *testing.T) {
			t.Parallel()

			_, err := Normalize(invalidCEP)
			if err == nil {
				t.Fatalf("expected error for cep %q", invalidCEP)
			}
		})
	}
}
