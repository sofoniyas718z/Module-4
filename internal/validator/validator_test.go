package validator

import "testing"

func TestValidator(t *testing.T) {
	var v Validator

	v.Check(true, "area", "must be provided")

	if !v.Valid() {
		t.Fatal("expected validator to be valid")
	}

	v.Check(false, "phone", "must contain 10 digits")
	v.Check(false, "dish_ids", "must contain at least one dish")

	if v.Valid() {
		t.Fatal("expected validator to be invalid")
	}

	if len(v.Errors) != 2 {
		t.Fatalf("expected 2 errors, got %d", len(v.Errors))
	}
}
