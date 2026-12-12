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
