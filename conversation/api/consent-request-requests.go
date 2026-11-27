package conversationapi

import conversationmodel "go.proteos.ai/model/conversation"

// CreateConsentRequestRequest asks one email address for a double opt-in to
// one purpose: the contact is found by the address or created, the request
// is recorded in its permission ledger (opt_in_requested), and a
// confirmation email is sent from ConnectionId. Nothing is opted in until
// the owner of the address confirms.
type CreateConsentRequestRequest struct {
	// ConnectionId is the email mailbox the confirmation is sent from.
	ConnectionId string `json:"connection_id" binding:"required"`
	Email        string `json:"email" binding:"required"`
	// Purpose is one of service, sales, marketing, newsletter.
	Purpose conversationmodel.Purpose `json:"purpose" binding:"required"`
	// Name and Locale are given to a contact created for the address; an
	// existing contact keeps its own. Locale also picks the language of the
	// confirmation when the contact has none.
	Name   string `json:"name,omitempty"`
	Locale string `json:"locale,omitempty"`
	// Evidence is kept with the request and the opt-in: form_url (the
	// sign-up form, also linked from an expired confirmation page),
	// consent_text (the wording the person agreed to), and anything else.
	Evidence map[string]any `json:"evidence,omitempty"`
}
