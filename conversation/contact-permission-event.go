package conversationmodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// ContactPermissionEvent is one entry in the append-only ledger of everything
// that changes our permission to contact a person, from BOTH authorities: the
// subject's consent (opt_in/opt_out) and our own suppression decisions
// (block/unblock). Named "permission" — the superset — so GDPR's legal term
// "consent" stays precise for the one axis it names.
//
// The ledger is the legal source of truth (GDPR Art. 7(1) demonstrability);
// the ConsentStatus and IsBlocked fields on Contact/ContactAddress are derived
// projections of it by event type. Append-only: rows are never updated, so
// there is no updated_* audit.
type ContactPermissionEvent struct {
	Id        string `json:"id"`
	OrgId     string `json:"org_id"`
	ContactId string `json:"contact_id"`
	// ContactAddressId scopes the event to one address ("this email opted
	// out"); empty = contact-level (all channels).
	ContactAddressId string              `json:"contact_address_id,omitempty"`
	Event            PermissionEventType `json:"event"`
	// Purpose narrows a consent event to one purpose; empty = all purposes.
	Purpose Purpose `json:"purpose,omitempty"`
	// Basis is the legal basis the event asserts (consent, legitimate_interest,
	// contract, erasure, …). Free-form string, snake_case by convention.
	Basis  string                `json:"basis,omitempty"`
	Source PermissionEventSource `json:"source"`
	// OccurredAt is when the consent/suppression act actually happened — the
	// derivation ordering key. Distinct from CreatedAt (when we recorded it):
	// an imported historical opt-out occurred long before it was recorded.
	OccurredAt time.Time `json:"occurred_at"`
	Note       string    `json:"note,omitempty"`
	// Evidence is the proof trail: message id, unsubscribe-link token, import
	// batch reference — whatever demonstrates the event really happened.
	Evidence map[string]any `json:"evidence,omitempty"`
	// ExternalRef is the caller's own key for the fact this event records
	// (e.g. one HubSpot subscription status). Unique per org when set: the
	// same fact delivered again is not recorded twice. Empty = no key.
	ExternalRef string         `json:"external_ref,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	CreatedBy   common.UserRef `json:"created_by"`
}

// ContactPurposeStatus is the consent state of one contact for one purpose,
// derived from the ledger: the contact-level events for that purpose and for
// all purposes, latest occurred_at wins. Not stored.
type ContactPurposeStatus struct {
	Purpose Purpose       `json:"purpose"`
	Status  ConsentStatus `json:"status"`
	// DecidedByEventId is the ledger event that set Status; empty when unknown.
	DecidedByEventId string `json:"decided_by_event_id,omitempty"`
	// IsInherited is true when that event applies to all purposes.
	IsInherited bool `json:"is_inherited"`
	// OptedOutAddressIds lists the addresses opted out for this purpose (or for
	// all purposes) on their own scope, which the contact-level status hides.
	OptedOutAddressIds []string `json:"opted_out_address_ids"`
	// OptedInAddressIds lists the addresses whose own latest event for this
	// purpose (or for all purposes) is an opt-in, such as a double opt-in
	// confirmed for one address. The contact-level status hides them too.
	OptedInAddressIds []string `json:"opted_in_address_ids"`
	// PendingAddressIds lists the addresses with a double opt-in for this
	// purpose waiting to be confirmed; ExpiredAddressIds those whose request
	// was never confirmed in time. Neither changes Status.
	PendingAddressIds []string `json:"pending_address_ids"`
	ExpiredAddressIds []string `json:"expired_address_ids"`
}
