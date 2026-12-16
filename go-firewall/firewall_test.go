package firewall

import (
	"testing"

	"github.com/google/uuid"
)

func TestPinnedModule(t *testing.T) {
	const expected = "936daa01-629d-4d8d-8f5a-e65b8d6ef270"
	id, err := uuid.Parse(expected)
	if err != nil || id.String() != expected {
		t.Fatalf("uuid round trip: %v, %v", id, err)
	}
}
