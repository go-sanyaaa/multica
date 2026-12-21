package handler

import (
	"regexp"
	"strconv"
)

var editorSSHAddressPattern = regexp.MustCompile(`^(?:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,63}@)?[a-zA-Z0-9][a-zA-Z0-9._-]{0,252}(?::([0-9]{1,5}))?$`)

func validEditorSSHAddress(address string) bool {
	match := editorSSHAddressPattern.FindStringSubmatch(address)
	if match == nil {
		return false
	}
	if match[1] == "" {
		return true
	}
	port, err := strconv.Atoi(match[1])
	return err == nil && port >= 1 && port <= 65535
}
