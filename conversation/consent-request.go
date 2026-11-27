package conversationmodel

import "time"

// ConsentRequest is one double opt-in: a person asked (on a sign-up form, in
// a workflow) to get one purpose at one address, and a confirmation email was
// sent there. The opt-in is written only when the owner of the address
// confirms through the link in it. Only the hash of the link's token is
// stored.
type ConsentRequest struct {
	Id        string `json:"id"`
	OrgId     string `json:"org_id"`
	ContactId string `json:"contact_id"`
	// Address is the email address asked for and confirmed, lower-cased.
	Address string  `json:"address"`
	Purpose Purpose `json:"purpose"`
	// ConnectionId is the mailbox the confirmation email went out from;
	// MessageId is that email.
	ConnectionId string `json:"connection_id"`
	MessageId    string `json:"message_id,omitempty"`
	// RequestedEventId is the opt_in_requested event in the contact's
	// permission ledger.
	RequestedEventId string `json:"requested_event_id,omitempty"`
	// Evidence is what proves the request: the sign-up form's address
	// (form_url), the consent wording shown (consent_text), and whatever else
	// the caller keeps.
	Evidence    map[string]any `json:"evidence,omitempty"`
	TokenHash   string         `json:"-"`
	ExpiresAt   time.Time      `json:"expires_at"`
	ConfirmedAt *time.Time     `json:"confirmed_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}
