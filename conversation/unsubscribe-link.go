package conversationmodel

import "time"

// UnsubscribeUrlPlaceholder is what `{{ unsubscribe_url }}` renders to before
// a message exists: step copy and templates are rendered by their caller, and
// the recipient's own link is minted only when the email is sent. The send
// swaps every occurrence for that link. An email sent without one (a test
// send, a preview) gets the address of a page that says so.
//
// It is an https address so that it survives the html policy inside an href,
// under a top-level domain that can never resolve.
const UnsubscribeUrlPlaceholder = "https://unsubscribe.invalid/link"

// UnsubscribeLink is the unsubscribe link one sent email carries: who it was
// sent to and which message, conversation and mailbox it belongs to. Only the
// hash of its token is stored. Whether the address is unsubscribed is not kept
// here: the contact's permission ledger says.
type UnsubscribeLink struct {
	Id             string `json:"id"`
	OrgId          string `json:"org_id"`
	MessageId      string `json:"message_id"`
	ConversationId string `json:"conversation_id"`
	ConnectionId   string `json:"connection_id"`
	// ContactId is the recipient's contact when the send knew it.
	ContactId string `json:"contact_id,omitempty"`
	// Address is the email address the message was sent to, lower-cased.
	Address string `json:"address"`
	// Purpose is the purpose of the message, which the link unsubscribes the
	// contact from; empty unsubscribes from all purposes (links minted before
	// purposes existed, and sends that named none).
	Purpose   Purpose   `json:"purpose,omitempty"`
	TokenHash string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// MessageLayout is the layout an email went out in, as stored on the message:
// a snapshot, since the layout itself may change or go.
type MessageLayout struct {
	Id   string `json:"id"`
	Key  string `json:"key,omitempty"`
	Name string `json:"name"`
	// Html is the frame, with `{{ content }}` where the body goes.
	Html string `json:"html"`
	// Text is the frame of the plain part; empty leaves the text as written.
	Text string `json:"text,omitempty"`
}
