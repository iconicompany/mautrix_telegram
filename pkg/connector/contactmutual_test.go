package connector

import (
	"slices"
	"testing"

	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/database"
)

func TestAddContactIdentifier(t *testing.T) {
	ghostWith := func(identifiers ...string) *bridgev2.Ghost {
		return &bridgev2.Ghost{Ghost: &database.Ghost{Identifiers: identifiers}}
	}
	tests := []struct {
		name   string
		resp   *bridgev2.ResolveIdentifierResponse
		mutual bool
		want   []string
	}{
		{"cached mutual", &bridgev2.ResolveIdentifierResponse{Ghost: ghostWith("telegram:a", "tel:+1")}, true, []string{"telegram:a", "tel:+1", "contact:mutual"}},
		{"cached one-way", &bridgev2.ResolveIdentifierResponse{Ghost: ghostWith("telegram:a")}, false, []string{"telegram:a", "contact:one-way"}},
		{"fresh info newer than ghost", &bridgev2.ResolveIdentifierResponse{Ghost: ghostWith(), UserInfo: &bridgev2.UserInfo{Identifiers: []string{"telegram:b"}}}, true, []string{"telegram:b", "contact:mutual"}},
		{"ghost longer than fresh info", &bridgev2.ResolveIdentifierResponse{Ghost: ghostWith("telegram:a", "tel:+1"), UserInfo: &bridgev2.UserInfo{Identifiers: []string{"telegram:a"}}}, true, []string{"telegram:a", "tel:+1", "contact:mutual"}},
		{"no identifiers", &bridgev2.ResolveIdentifierResponse{Ghost: ghostWith()}, false, []string{"contact:one-way"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.resp.Ghost.Identifiers)
			got := addContactIdentifier(tt.resp, tt.mutual)
			if !slices.Equal(got.UserInfo.Identifiers, tt.want) {
				t.Errorf("identifiers = %v, want %v", got.UserInfo.Identifiers, tt.want)
			}
			// provisionutil returns the ghost's identifiers unless UserInfo has more of them.
			if len(got.UserInfo.Identifiers) <= len(got.Ghost.Identifiers) {
				t.Error("provisioning API would drop the mark")
			}
			if !slices.Equal(got.Ghost.Identifiers, before) {
				t.Errorf("ghost identifiers changed: %v", got.Ghost.Identifiers)
			}
		})
	}
}
