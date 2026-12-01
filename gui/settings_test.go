package gui

import "testing"

func TestConvertSettingValue(t *testing.T) {
	tests := []struct {
		name    string
		spec    settingSpec
		value   string
		want    string
		wantErr bool
	}{
		{
			name:  "no conversion",
			spec:  settingSpec{scale: 0},
			value: "hello",
			want:  "hello",
		},
		{
			name:  "scale one",
			spec:  settingSpec{scale: 1},
			value: "123",
			want:  "123",
		},
		{
			name:  "KiB to bytes",
			spec:  settingSpec{unit: unitKiB, scale: kibibytesToBytes},
			value: "1.5",
			want:  "1536",
		},
		{
			name:  "seconds to milliseconds",
			spec:  settingSpec{unit: unitSeconds, scale: secondsToMilliseconds},
			value: "1.5",
			want:  "1500",
		},
		{
			name:  "round fractional result",
			spec:  settingSpec{scale: secondsToMilliseconds},
			value: "1.2345",
			want:  "1235",
		},
		{
			name:    "invalid number",
			spec:    settingSpec{unit: unitKiB, scale: kibibytesToBytes},
			value:   "abc",
			wantErr: true,
		},
		{
			name:    "NaN",
			spec:    settingSpec{unit: unitKiB, scale: kibibytesToBytes},
			value:   "NaN",
			wantErr: true,
		},
		{
			name:    "positive infinity",
			spec:    settingSpec{unit: unitKiB, scale: kibibytesToBytes},
			value:   "+Inf",
			wantErr: true,
		},
		{
			name:    "overflow",
			spec:    settingSpec{scale: kibibytesToBytes},
			value:   "1e+300",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertSettingValue(tt.spec, tt.value)

			if (err != nil) != tt.wantErr {
				t.Fatalf("convertSettingValue() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err == nil && got != tt.want {
				t.Errorf("convertSettingValue() = %q, want %q", got, tt.want)
			}
		})
	}
}
