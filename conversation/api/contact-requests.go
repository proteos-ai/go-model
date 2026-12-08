package conversationapi

import (
	"time"

	"go.proteos.ai/model/common"
	conversationmodel "go.proteos.ai/model/conversation"
)

// SearchContactsQuery filters the org's contact directory. Q matches
// (case-insensitive) against the contact name AND its address values/names —
// handled in the repo across the join. Status defaults to active (merged and
// erased tombstones never appear unless asked for explicitly).
type SearchContactsQuery struct {
	Q      *string                          `json:"q" form:"q"`
	Status *conversationmodel.ContactStatus `json:"status" form:"status"`
	// GroupKey filters to members of one contact group (drives group-member
	// lists in the UI).
	GroupKey *string `json:"group_key" form:"group_key"`
	// PlatformUserId narrows to the contact bound to one platform user (at
	// most one active contact per user per org); PlatformUserIdMe resolves to
	// the caller — a client's way to its own contact.
	PlatformUserId *string `json:"platform_user_id" form:"platform_user_id"`
	common.Pagination
	common.Sorting
}

// PlatformUserIdMe is the SearchContactsQuery.PlatformUserId value that
// resolves to the requesting user.
const PlatformUserIdMe = "me"

type SearchContactsResponse struct {
	Meta common.ResponseMeta         `json:"meta"`
	Data []conversationmodel.Contact `json:"data"`
}

// UpdateContactRequest is the PATCH surface — the user-editable subset only.
// Any accepted change flips HasManualEdits (the auto-merge thinness gate).
// Status accepts active|archived (merged/erased are lifecycle outcomes, never
// set directly); blocking goes through the block/unblock endpoints so it is
// ledgered, never patched.
type UpdateContactRequest struct {
	Name         *string                          `json:"name"`
	Status       *conversationmodel.ContactStatus `json:"status"`
	HasLegalHold *bool                            `json:"has_legal_hold"`
	// Timezone is an IANA zone name (Europe/Berlin); Locale a BCP-47 language
	// tag with optional region (de-CH). Both are normalized server-side and
	// rejected with 400 contact_timezone_invalid / contact_locale_invalid when
	// unparseable; '' clears (the next directory sweep may refill it).
	Timezone *string `json:"timezone"`
	Locale   *string `json:"locale"`
	// GroupKey assigns the contact to a contact group ('' clears the
	// assignment). Any user-initiated change stamps GroupSource=manual, which
	// tone synthesis treats as authoritative and never overrides.
	GroupKey *string `json:"group_key"`
}

// CreateContactRequest manually mints a contact with at least one address.
// Addresses are canonicalized and probed synchronously; any address already
// owned by an existing contact rejects the create with 409
// contact_address_taken (use that contact, or merge — a manual create never
// silently adopts identity).
//
// With PlatformUserId the request is a colleague's: the contact bound to
// that platform user is ENSURED (created from the account directory, or the
// existing one — every colleague has exactly one) and the addresses are
// attached to it; Name is then optional (fills an empty name only) and
// Addresses may be empty. 404 platform_user_not_found outside the org, 409
// contact_platform_user_conflict when their email is owned by a contact
// bound to someone else. The response is 200 when the contact already
// existed, 201 when this request created it.
type CreateContactRequest struct {
	Name      string                        `json:"name"`
	Addresses []AttachContactAddressRequest `json:"addresses" binding:"dive"`
	// PlatformUserId turns the create into "the contact of this colleague".
	PlatformUserId string `json:"platform_user_id"`
	// Timezone (IANA) and Locale (BCP-47) — optional, normalized and validated
	// exactly as on PATCH.
	Timezone string `json:"timezone"`
	Locale   string `json:"locale"`
}

// MergeContactsRequest folds source_contact_id INTO the path contact (the path
// contact is the winner).
type MergeContactsRequest struct {
	SourceContactId string `json:"source_contact_id" binding:"required"`
}

// RecordPermissionEventRequest appends one entry to the contact's permission
// ledger. ContactAddressId scopes it to one address; empty = contact-level.
// OccurredAt defaults to now; Source defaults to api. block/unblock events are
// accepted here too (they flip IsBlocked), though the dedicated block/unblock
// endpoints are the ergonomic path.
type RecordPermissionEventRequest struct {
	ContactAddressId string `json:"contact_address_id"`
	// Address scopes the event to the contact's address with this value (an
	// email address, a phone number) when the caller does not know its id.
	// Refused with 400 when the contact has no such address. Ignored when
	// ContactAddressId is set.
	Address string                                `json:"address,omitempty"`
	Event   conversationmodel.PermissionEventType `json:"event" binding:"required"`
	// Purpose narrows the event to one purpose; empty = all purposes. An
	// opt_out for transactional is refused (400 purpose_not_opt_outable).
	Purpose    conversationmodel.Purpose               `json:"purpose,omitempty"`
	Basis      string                                  `json:"basis"`
	Source     conversationmodel.PermissionEventSource `json:"source"`
	OccurredAt *time.Time                              `json:"occurred_at"`
	Note       string                                  `json:"note"`
	Evidence   map[string]any                          `json:"evidence"`
	// ExternalRef is the caller's own key for the fact (a sync's id for one
	// upstream status). When an event with this key already exists in the
	// org, nothing is recorded and the contact comes back unchanged.
	ExternalRef string `json:"external_ref,omitempty"`
}

// PermissionEventRecordedPayload is the body of permission_event.recorded:
// the ledger row as stored, the address it is scoped to (nil for a
// contact-level event), and the contact's email addresses, which a
// contact-level event covers.
type PermissionEventRecordedPayload struct {
	Event          conversationmodel.ContactPermissionEvent `json:"event"`
	Address        *conversationmodel.ContactAddress        `json:"address,omitempty"`
	EmailAddresses []string                                 `json:"email_addresses"`
}

// ListPermissionEventsResponse is a contact's whole permission ledger, newest
// first by occurred_at, with the consent state of each opt-outable purpose
// derived from it.
type ListPermissionEventsResponse struct {
	Data     []conversationmodel.ContactPermissionEvent `json:"data"`
	Purposes []conversationmodel.ContactPurposeStatus   `json:"purposes"`
}

// BlockContactRequest optionally scopes a block/unblock to one address; empty
// = person-level. Note rides into the ledger event.
type BlockContactRequest struct {
	ContactAddressId string `json:"contact_address_id"`
	Note             string `json:"note"`
}

// SearchContactMergeProposalsQuery pages the duplicate review queue.
type SearchContactMergeProposalsQuery struct {
	Status *conversationmodel.MergeProposalStatus `json:"status" form:"status"`
	common.Pagination
	common.Sorting
}

type SearchContactMergeProposalsResponse struct {
	Meta common.ResponseMeta                      `json:"meta"`
	Data []conversationmodel.ContactMergeProposal `json:"data"`
}

// ResolveContactsRequest is the service-to-service resolution door
// (POST /conversations/v1/contacts/resolve, X-Internal-Token): a batch of
// sightings another first-party service observed (calendar attendees) that
// must land on contacts through the ONE resolution algorithm. OrgId rides in
// the body because the caller holds no user token. Observations are
// email-keyed: ExternalId is the e-mail address as observed.
type ResolveContactsRequest struct {
	// binding (not validate) tags: the route validates through gin's
	// binding.Validator, which reads only the binding tag.
	OrgId        string                                 `json:"org_id" binding:"required"`
	Source       conversationmodel.ContactAddressSource `json:"source" binding:"omitempty,oneof=sync ingest"`
	Observations []conversationmodel.ContactObservation `json:"observations" binding:"required,min=1,max=200,dive"`
}

// ResolveContactsResponse is index-aligned with the request's observations;
// an unresolvable sighting comes back with an empty contact_id (enrichment is
// a garnish, never a gate).
type ResolveContactsResponse struct {
	Data []conversationmodel.ContactRef `json:"data"`
}

// SearchContactMergesQuery pages the org's merge audit, newest first,
// optionally narrowed to the merges a contact won or lost.
type SearchContactMergesQuery struct {
	WinnerContactId string `json:"winner_contact_id" form:"winner_contact_id"`
	LoserContactId  string `json:"loser_contact_id" form:"loser_contact_id"`
	common.Pagination
}

type SearchContactMergesResponse struct {
	Meta common.ResponseMeta              `json:"meta"`
	Data []conversationmodel.ContactMerge `json:"data"`
}

// SplitContactRequest moves some of a contact's addresses and record links
// to a new contact named Name — the inverse of a merge, for two people who
// ended up as one. The addresses' ledger events move with them.
type SplitContactRequest struct {
	Name          string   `json:"name" binding:"required"`
	AddressIds    []string `json:"address_ids"`
	RecordLinkIds []string `json:"record_link_ids"`
}

// ReassignContactHistoryRequest points the history copies of a contact's
// addresses — conversation and message participant entries, channel events
// and actions — that still name another contact at it: the repair for
// addresses moved before split and undo-merge carried their history along.
// Only entries naming one of FromContactIds (or a contact merged into one)
// change. AddressIds defaults to all of the contact's addresses.
type ReassignContactHistoryRequest struct {
	FromContactIds []string `json:"from_contact_ids" binding:"required"`
	AddressIds     []string `json:"address_ids"`
}

// ReassignContactHistoryResponse counts the rows rewritten.
type ReassignContactHistoryResponse struct {
	Conversations  int `json:"conversations"`
	Messages       int `json:"messages"`
	ChannelEvents  int `json:"channel_events"`
	ChannelActions int `json:"channel_actions"`
}
