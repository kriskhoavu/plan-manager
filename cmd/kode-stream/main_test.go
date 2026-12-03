package main

import "testing"

func TestStorageRepairRequiresExplicitConfirmation(t *testing.T) {
	if err := runStorage([]string{"repair-legacy-items"}); err == nil {
		t.Fatal("repair ran without --confirm")
	}
}
