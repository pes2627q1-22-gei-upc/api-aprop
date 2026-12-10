package user_model

import "testing"

func TestValidUsername(t *testing.T) {
	valid := []string{
		"abc",
		"pepe",
		"pepe.garcia",
		"pepe-garcia",
		"pepe_garcia",
		"a.b",
		"a.-b",
		"A1.b_c-d",
		"abc123",
	}
	for _, username := range valid {
		if !ValidUsername(username) {
			t.Errorf("ValidUsername(%q) = false, want true", username)
		}
	}

	invalid := []string{
		"",
		"ab",
		"a",
		".pepe",
		"pepe.",
		"pepe..garcia",
		"a..b",
		"..",
		"...",
		"pepe garcia",
		"pepe@garcia",
		"@pepe",
		"-pepe",
		"pepe-",
		"_pepe",
		"pepe_",
		".",
		"pepe.garcia.",
		"this-username-is-way-too-long-for-us",
		"josé",
	}
	for _, username := range invalid {
		if ValidUsername(username) {
			t.Errorf("ValidUsername(%q) = true, want false", username)
		}
	}

	exact30 := "a" + "1234567890123456789012345678" + "b" // 1 + 28 + 1
	if len(exact30) != 30 || !ValidUsername(exact30) {
		t.Errorf("30-character username %q (len %d) should be valid", exact30, len(exact30))
	}
	tooLong := exact30 + "c"
	if ValidUsername(tooLong) {
		t.Errorf("31-character username should be invalid")
	}
}
