package ui

import (
	"testing"

	"munazzil/engine"
)

func TestActiveQueueNameFromOverride(t *testing.T) {
	u, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u.SetQueuesForTest([]engine.QueueInfo{{ID: "main", Name: "الطابور الرئيسي", Count: 3, Running: true}, {ID: "q-music", Name: "طابور الموسيقى"}})
	if got := u.activeQueueName(); got != "الطابور الرئيسي" {
		t.Fatalf("got %q", got)
	}
}
