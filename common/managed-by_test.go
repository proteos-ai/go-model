package common

import (
	"errors"
	"testing"
)

func TestResolveManagedBy(t *testing.T) {
	admin := ManagedByCaller{IsPlatformAdmin: true}
	member := ManagedByCaller{}

	cases := []struct {
		name      string
		requested ManagedBy
		stored    ManagedBy
		caller    ManagedByCaller
		want      ManagedBy
		wantErr   error
	}{
		{name: "create without a value is org", caller: member, want: ManagedByOrg},
		{name: "an edit that omits it keeps platform", stored: ManagedByPlatform, caller: admin, want: ManagedByPlatform},
		{name: "an org cannot stamp a resource platform", requested: ManagedByPlatform, caller: member, wantErr: ErrPlatformManaged},
		{name: "an org cannot edit a platform resource", stored: ManagedByPlatform, caller: member, wantErr: ErrPlatformManaged},
		{name: "an org cannot take the platform stamp off", requested: ManagedByOrg, stored: ManagedByPlatform, caller: member, wantErr: ErrPlatformManaged},
		{name: "an admin can hand a resource back to the org", requested: ManagedByOrg, stored: ManagedByPlatform, caller: admin, want: ManagedByOrg},
		{name: "an admin can stamp an org resource platform", requested: ManagedByPlatform, stored: ManagedByOrg, caller: admin, want: ManagedByPlatform},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveManagedBy(tc.requested, tc.stored, tc.caller)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("managed_by = %q, want %q", got, tc.want)
			}
		})
	}

	if _, err := ResolveManagedBy("partner", "", admin); !errors.As(err, &UnknownManagedByError{}) {
		t.Fatalf("unknown value: err = %v, want UnknownManagedByError", err)
	}
}

// A module can also be a third party's. Who shipped the code decides where
// it may run, so the stamp is a platform admin's to set and to take off.
func TestResolveModuleManagedBy(t *testing.T) {
	admin := ManagedByCaller{IsPlatformAdmin: true}
	member := ManagedByCaller{}

	cases := []struct {
		name      string
		requested ManagedBy
		stored    ManagedBy
		caller    ManagedByCaller
		want      ManagedBy
		wantErr   error
	}{
		{name: "an admin can stamp a module third party", requested: ManagedByThirdParty, stored: ManagedByOrg, caller: admin, want: ManagedByThirdParty},
		{name: "a deploy that omits it keeps third party", stored: ManagedByThirdParty, caller: admin, want: ManagedByThirdParty},
		{name: "an org cannot stamp a module third party", requested: ManagedByThirdParty, caller: member, wantErr: ErrPlatformManaged},
		{name: "an org cannot relabel a third-party module as its own", requested: ManagedByOrg, stored: ManagedByThirdParty, caller: member, wantErr: ErrPlatformManaged},
		// Only the stamp is guarded: the org redeploys, deactivates and
		// deletes a vendor's module in its own org, and the stamp stays.
		{name: "an org can change a third-party module, which keeps its stamp", stored: ManagedByThirdParty, caller: member, want: ManagedByThirdParty},
		{name: "an org can name the stamp a third-party module already has", requested: ManagedByThirdParty, stored: ManagedByThirdParty, caller: member, want: ManagedByThirdParty},
		{name: "an org cannot turn a third-party module into a platform one", requested: ManagedByPlatform, stored: ManagedByThirdParty, caller: member, wantErr: ErrPlatformManaged},
		{name: "an org module stays the org's", stored: ManagedByOrg, caller: member, want: ManagedByOrg},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveManagedByAmong(ModuleManagedByValues, tc.requested, tc.stored, tc.caller)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("managed_by = %q, want %q", got, tc.want)
			}
		})
	}

	// Only modules take the value: an entity or a workflow cannot be stamped
	// with it, by anyone.
	if _, err := ResolveManagedBy(ManagedByThirdParty, "", admin); !errors.As(err, &UnknownManagedByError{}) {
		t.Fatalf("third party outside modules: err = %v, want UnknownManagedByError", err)
	}
	if !NeedsPlatformAdmin(ManagedByThirdParty) {
		t.Fatal("a third-party value needs the platform-admin fact")
	}
	if NeedsPlatformAdmin("", ManagedByOrg) {
		t.Fatal("org values never need the platform-admin fact")
	}
}

// The rule names who may run embedded, so everything it does not name stays
// in the sandbox: a third party, a value from a newer build, and the empty
// value of a module that was not found.
func TestMayRunEmbedded(t *testing.T) {
	cases := map[ManagedBy]bool{
		ManagedByOrg:        true,
		ManagedByPlatform:   true,
		ManagedByThirdParty: false,
		"":                  false,
		"partner":           false,
	}
	for managedBy, want := range cases {
		if got := managedBy.MayRunEmbedded(); got != want {
			t.Errorf("%q may run embedded = %v, want %v", managedBy, got, want)
		}
	}
}
