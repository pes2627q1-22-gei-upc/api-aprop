package notification_model

import "testing"

func TestConfigurable(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: AdminTypeName, want: false},
		{name: FriendRequestTypeName, want: false},
		{name: "Social", want: true},
		{name: "Recordatori", want: true},
		{name: "Recomanacio", want: true},
		{name: "Valoracio", want: true},
		{name: "Cancelacio", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Configurable(tt.name); got != tt.want {
				t.Errorf("Configurable(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}
