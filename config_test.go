package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublicConfig(t *testing.T) {
	b, err := os.ReadFile("config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig("config.yaml"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	for _, bad := range []string{
		strings.Replace(string(b), "telegram:", "telegram:\n  chat_ids: [123]", 1),
		"news:\n  query_list: [test]\n  time_window_hours: 24\n  pull_interval_seconds: 0\ntelegram:\n  delay_seconds: 1",
	} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadConfig(path); err == nil {
			t.Fatal("invalid or private settings accepted")
		}
	}
}
func TestRecipients(t *testing.T) {
	ids, err := parseChatIDs(" -1001234567890, 42,42 ")
	if err != nil || strings.Join(ids, ",") != "-1001234567890,42" {
		t.Fatal("wrong recipients")
	}
	for _, v := range []string{"", "0", "42,", "42,private", "99999999999999999999999999999"} {
		if _, err := parseChatIDs(v); err == nil || (len(v) > 2 && strings.Contains(err.Error(), v)) {
			t.Fatal("invalid ID accepted or disclosed")
		}
	}
}
