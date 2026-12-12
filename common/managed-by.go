package common

import (
	"database/sql/driver"
	"errors"
	"fmt"
)

// ManagedBy says who controls a config resource's definition: the org that
// uses it, or the platform (Proteos), which ships it into the org. Stored per
// row as `managed_by` (NOT NULL DEFAULT 'org'), so platform-managed resources
// live in each org like any other row; only who may change (and, for some
// kinds, see) them differs.
//
// Not to be confused with the attribute flag is_platform_managed, which marks
// the built-in record fields (id, created_at, …), not a resource definition.
type ManagedBy string

const (
	// ManagedByOrg is the default: the org manages the resource itself.
	ManagedByOrg ManagedBy = "org"
	// ManagedByPlatform marks a resource Proteos ships and maintains. Only a
	// platform admin may create, change or delete one.
	ManagedByPlatform ManagedBy = "platform"
)

// Value implements driver.Valuer: an unset value stores as org, the column
// default, so a write that never mentions managed_by passes the column's
// org | platform check.
func (managedBy ManagedBy) Value() (driver.Value, error) {
	if managedBy == "" {
		return string(ManagedByOrg), nil
	}
	return string(managedBy), nil
}

// ErrPlatformManaged rejects a change to (or into) a platform-managed resource
// by a caller the platform does not let manage it. Each service maps it to its
// own HTTP error: a hidden kind answers not-found, a visible one forbidden.
var ErrPlatformManaged = errors.New("the resource is managed by the platform")

// UnknownManagedByError names a value outside org | platform.
type UnknownManagedByError struct{ Value ManagedBy }

func (err UnknownManagedByError) Error() string {
	return fmt.Sprintf("unknown managed_by %q (want %q or %q)", err.Value, ManagedByOrg, ManagedByPlatform)
}

// ManagedByCaller is what the managed-by rules know about the caller. It is a
// struct so a later gate (the org's paid package) can join the platform-admin
// fact without touching any call site.
type ManagedByCaller struct {
	IsPlatformAdmin bool
}

// CanManage reports whether the caller may change a resource managed by
// managedBy. An empty value reads as org, the column default.
func CanManage(managedBy ManagedBy, caller ManagedByCaller) bool {
	return managedBy != ManagedByPlatform || caller.IsPlatformAdmin
}

// ResolveManagedBy decides the managed_by a write stores. requested is the
// value on the request; empty keeps stored, so a deploy or an edit that does
// not mention it never changes it. stored is the current value (empty on
// create, which reads as org). The caller must be able to manage both the
// current and the resulting value, so neither stamping a resource as
// platform-managed nor taking that stamp off is open to an org.
func ResolveManagedBy(requested ManagedBy, stored ManagedBy, caller ManagedByCaller) (ManagedBy, error) {
	if stored == "" {
		stored = ManagedByOrg
	}
	resolved := requested
	if resolved == "" {
		resolved = stored
	}
	if resolved != ManagedByOrg && resolved != ManagedByPlatform {
		return "", UnknownManagedByError{Value: resolved}
	}
	if !CanManage(stored, caller) || !CanManage(resolved, caller) {
		return "", ErrPlatformManaged
	}
	return resolved, nil
}

// NeedsPlatformAdmin reports whether any value is platform — the cue to
// resolve the (remote) platform-admin fact at all, so reads and writes of
// org-managed resources never pay for it.
func NeedsPlatformAdmin(values ...ManagedBy) bool {
	for _, value := range values {
		if value == ManagedByPlatform {
			return true
		}
	}
	return false
}
