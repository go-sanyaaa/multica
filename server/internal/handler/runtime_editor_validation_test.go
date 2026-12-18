package handler

import "testing"

func TestEditorSSHAddressPureValidation(t *testing.T) {
	for _, value := range []string{"host", "user@host", "host:2222", "user@host:2222"} {
		if !validEditorSSHAddress(value) {
			t.Errorf("rejected %s", value)
		}
	}
	for _, value := range []string{"-host", "host:0", "host:65536", "ssh://host", "user:password@host"} {
		if validEditorSSHAddress(value) {
			t.Errorf("accepted %s", value)
		}
	}
}
