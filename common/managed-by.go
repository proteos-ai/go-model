package common

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ManagedBy says who controls a config resource's definition: the org that
// uses it, the platform (Proteos), which ships it into the org, or, for a
// module, a third party. Stored per row as `managed_by` (NOT NULL DEFAULT
// 'org'), so resources the org does not manage live in each org like any
// other row; only who may change (and, for some kinds, see) them differs.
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
	// ManagedByThirdParty marks a module an outside vendor ships: code neither
	// the org nor Proteos wrote. Only modules take it (see
	// ModuleManagedByValues), and only a platform admin may set or remove it,
	// so an org cannot relabel a vendor's module as its own.
	ManagedByThirdParty ManagedBy = "third_party"
)

// ManagedByValues are the values every managed resource takes.
var ManagedByValues = []ManagedBy{ManagedByOrg, ManagedByPlatform}

// ModuleManagedByValues are the values a module takes: a module is how code
// reaches an org, so it alone can say a third party shipped it.
var ModuleManagedByValues = []ManagedBy{ManagedByOrg, ManagedByPlatform, ManagedByThirdParty}

// MayRunEmbedded reports whether code shipped under managedBy may run inside
// the app's own page instead of a sandboxed frame. It names who may, so it
// fails closed: a third party, a value this build does not know and the empty
// value of a module that was not found all answer false.
func (managedBy ManagedBy) MayRunEmbedded() bool {
	return managedBy == ManagedByOrg || managedBy == ManagedByPlatform
}

// Value implements driver.Valuer: an unset value stores as org, the column
// default, so a write that never mentions managed_by passes the column's
// org | platform check.
func (managedBy ManagedBy) Value() (driver.Value, error) {
	if managedBy == "" {
		return string(ManagedByOrg), nil
	}
	return string(managedBy), nil
}

// ErrPlatformManaged rejects a change the platform does not let the caller
// make: changing a platform-managed resource, or putting a platform or
// third-party stamp on a resource or taking it off. Each service maps it to its
// own HTTP error: a hidden kind answers not-found, a visible one forbidden.
var ErrPlatformManaged = errors.New("the resource is managed by the platform")

// UnknownManagedByError names a value the resource does not take. Accepted
// lists what it does; empty reads as ManagedByValues.
type UnknownManagedByError struct {
	Value    ManagedBy
	Accepted []ManagedBy
}

func (err UnknownManagedByError) Error() string {
	accepted := err.Accepted
	if len(accepted) == 0 {
		accepted = ManagedByValues
	}
	names := make([]string, len(accepted))
	for index, value := range accepted {
		names[index] = strconv.Quote(string(value))
	}
	last := len(names) - 1
	want := names[last]
	if last > 0 {
		want = strings.Join(names[:last], ", ") + " or " + want
	}
	return fmt.Sprintf("unknown managed_by %q (want %s)", err.Value, want)
}

// ManagedByCaller is what the managed-by rules know about the caller. It is a
// struct so a later gate (the org's paid package) can join the platform-admin
// fact without touching any call site.
type ManagedByCaller struct {
	IsPlatformAdmin bool
}

// CanManage reports whether the caller may change a resource managed by
// managedBy. An empty value reads as org, the column default. A third-party
// module is the org's to redeploy, deactivate and delete like its own: only
// its stamp is guarded (see CanRestamp).
func CanManage(managedBy ManagedBy, caller ManagedByCaller) bool {
	return managedBy != ManagedByPlatform || caller.IsPlatformAdmin
}

// CanRestamp reports whether the caller may turn a resource managed by from
// into one managed by to. Putting a platform or third-party stamp on and
// taking one off are a platform admin's: the stamp says who shipped the code,
// which decides where it may run, so an org cannot relabel a vendor's module
// as its own. Keeping the stamp is not restamping.
func CanRestamp(from ManagedBy, to ManagedBy, caller ManagedByCaller) bool {
	return from == to || caller.IsPlatformAdmin
}

// ResolveManagedBy decides the managed_by a write stores. requested is the
// value on the request; empty keeps stored, so a deploy or an edit that does
// not mention it never changes it. stored is the current value (empty on
// create, which reads as org). The caller must be able to manage both the
// current and the resulting value, so neither stamping a resource as
// platform-managed nor taking that stamp off is open to an org.
func ResolveManagedBy(requested ManagedBy, stored ManagedBy, caller ManagedByCaller) (ManagedBy, error) {
	return ResolveManagedByAmong(ManagedByValues, requested, stored, caller)
}

// ResolveManagedByAmong is ResolveManagedBy for a resource that takes the
// accepted values, such as a module with ModuleManagedByValues.
func ResolveManagedByAmong(accepted []ManagedBy, requested ManagedBy, stored ManagedBy, caller ManagedByCaller) (ManagedBy, error) {
	if stored == "" {
		stored = ManagedByOrg
	}
	resolved := requested
	if resolved == "" {
		resolved = stored
	}
	if !slices.Contains(accepted, resolved) {
		return "", UnknownManagedByError{Value: resolved, Accepted: accepted}
	}
	if !CanManage(stored, caller) || !CanManage(resolved, caller) || !CanRestamp(stored, resolved, caller) {
		return "", ErrPlatformManaged
	}
	return resolved, nil
}

// NeedsPlatformAdmin reports whether any value is one a platform admin alone
// manages or stamps — the cue to resolve the (remote) platform-admin fact at all, so
// reads and writes of org-managed resources never pay for it.
func NeedsPlatformAdmin(values ...ManagedBy) bool {
	for _, value := range values {
		if value != "" && value != ManagedByOrg {
			return true
		}
	}
	return false
}
