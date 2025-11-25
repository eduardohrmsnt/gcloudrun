package validator

import "testing"

func TestIsValidBrazilianZipcode(t *testing.T) {
	tests := []struct {
		name    string
		zipcode string
		want    bool
	}{
		{
			name:    "valid zipcode",
			zipcode: "01310100",
			want:    true,
		},
		{
			name:    "valid zipcode with zeros",
			zipcode: "00000000",
			want:    true,
		},
		{
			name:    "invalid zipcode - too short",
			zipcode: "0131010",
			want:    false,
		},
		{
			name:    "invalid zipcode - too long",
			zipcode: "013101000",
			want:    false,
		},
		{
			name:    "invalid zipcode - with hyphen",
			zipcode: "01310-100",
			want:    false,
		},
		{
			name:    "invalid zipcode - with letters",
			zipcode: "0131010A",
			want:    false,
		},
		{
			name:    "invalid zipcode - empty",
			zipcode: "",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidBrazilianZipcode(tt.zipcode); got != tt.want {
				t.Errorf("IsValidBrazilianZipcode() = %v, want %v", got, tt.want)
			}
		})
	}
}

