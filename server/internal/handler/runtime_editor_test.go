package handler

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestEditorSSHAddressValidation(t *testing.T) {
	for _, address := range []string{"host", "user@host", "host:2222", "user@host:2222", "127.0.0.1:22"} {
		if !validEditorSSHAddress(address) {
			t.Errorf("rejected %q", address)
		}
	}
	for _, address := range []string{"", "-host", "ssh://host", "host:0", "host:65536", "host/path", "user:password@host", "host\n"} {
		if validEditorSSHAddress(address) {
			t.Errorf("accepted %q", address)
		}
	}
}

func TestEditorSSHAddressPatch(t *testing.T) {
	if testHandler == nil {
		t.Skip("database not available")
	}
	runtimeID, ownerID, memberID := runtimeVisibilityFixture(t)
	w := patchRuntimeCustomName(ownerID, runtimeID, map[string]any{"editor_ssh_address": " dev@host:2222 "})
	if w.Code != http.StatusOK {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	var response AgentRuntimeResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.EditorSSHAddress == nil || *response.EditorSSHAddress != "dev@host:2222" {
		t.Fatal("address not saved")
	}
	w = patchRuntimeCustomName(memberID, runtimeID, map[string]any{"editor_ssh_address": "other"})
	if w.Code != http.StatusForbidden {
		t.Fatalf("member write: %d", w.Code)
	}
	w = patchRuntimeCustomName(ownerID, runtimeID, map[string]any{"editor_ssh_address": "host:0", "custom_name": "must not save"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid address: %d", w.Code)
	}
	w = patchRuntimeCustomName(ownerID, runtimeID, map[string]any{"editor_ssh_address": ""})
	if w.Code != http.StatusOK {
		t.Fatalf("clear: %d", w.Code)
	}
	response = AgentRuntimeResponse{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.EditorSSHAddress != nil {
		t.Fatal("address not cleared")
	}
}

func TestEditorSSHAddressMachineFanout(t *testing.T) {
	if testHandler == nil {
		t.Skip("database not available")
	}
	runtimeID, ownerID, _ := runtimeVisibilityFixture(t)
	var daemonID string
	if err := testPool.QueryRow(t.Context(), `SELECT daemon_id FROM agent_runtime WHERE id=$1`, runtimeID).Scan(&daemonID); err != nil {
		t.Fatal(err)
	}
	var siblingID string
	if err := testPool.QueryRow(t.Context(), `INSERT INTO agent_runtime(workspace_id,daemon_id,name,runtime_mode,provider,status,device_info,metadata,owner_id) SELECT workspace_id,daemon_id,'SSH sibling',runtime_mode,'ssh-test-provider',status,device_info,metadata,owner_id FROM agent_runtime WHERE id=$1 RETURNING id`, runtimeID).Scan(&siblingID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = testPool.Exec(t.Context(), `DELETE FROM agent_runtime WHERE id=$1`, siblingID) })
	w := patchRuntimeCustomName(ownerID, runtimeID, map[string]any{"editor_ssh_address": "machine-host"})
	if w.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", w.Code, w.Body.String())
	}
	var address string
	if err := testPool.QueryRow(t.Context(), `SELECT editor_ssh_address FROM agent_runtime WHERE id=$1`, siblingID).Scan(&address); err != nil {
		t.Fatal(err)
	}
	if address != "machine-host" {
		t.Fatalf("sibling address: %q", address)
	}
}
