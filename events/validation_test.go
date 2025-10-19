package events

import "testing"

func TestValidation(t *testing.T) {
	result := IsValidTitle("re")
	if result {
		t.Errorf("Expected false, got %v", result)
	}

	result = IsValidTitle("This is test")
	if !result {
		t.Errorf("Expected true, got %v", result)
	}

	result = IsValidTitle("This is very long text for test. This is very long text for test. ")
	if result {
		t.Errorf("Expected false, got %v", result)
	}
}
