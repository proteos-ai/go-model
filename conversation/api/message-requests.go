package conversationapi

import (
	"time"

	"go.proteos.ai/model/common"
	conversationmodel "go.proteos.ai/model/conversation"
)

// SendMessageRequest sends an outbound message. Three addressing modes —
// exactly one, validated by logic.ValidateSendAddressing, not struct tags:
//   - reply: ConversationId set → send into that existing conversation's thread.
//   - thread: ReplyToMessageId set → reply targeted at ONE message. On channels
//     with a second thread level (Slack) this starts/continues the thread rooted
//     at that message (a child conversation carrying parent_conversation_id +
//     started_by_message_id); on email it is an anchored reply into the same
//     conversation (In-Reply-To/References point at the target instead of
//     thread-latest); channels with no message-targeted reply reject with
//     threads_not_supported.
//   - originate: neither set → ConnectionId + at least one To recipient
//     required; a new conversation is created (or an existing one reused when
//     the connector can resolve the destination key up front) and the connector
//     starts a fresh thread. Each recipient is a polymorphic target (kind
//     room|participant + the connector-side external id — a Slack channel or
//     user id, an email address). To may carry MULTIPLE participants (a group
//     thread; Slack opens an MPIM) or exactly one room. Cc/Bcc are email-only.
//     Subject is used by email. Routing always resolves conversation →
//     connection → connector server-side.
type SendMessageRequest struct {
	ConversationId   string                           `json:"conversation_id"`
	ReplyToMessageId string                           `json:"reply_to_message_id"`
	ConnectionId     string                           `json:"connection_id"`
	To               []conversationmodel.Recipient    `json:"to"`
	Cc               []conversationmodel.Recipient    `json:"cc,omitempty"`
	Bcc              []conversationmodel.Recipient    `json:"bcc,omitempty"`
	Subject          string                           `json:"subject"`
	Content          []conversationmodel.ContentBlock `json:"content"`
	// Attachments are files to send WITH the message. The client pre-uploads
	// each file to storage-service and references it here; the server downloads
	// the bytes under the caller's token and hands them to the channel
	// connector. Name is the display/file name (falls back to the id when
	// empty). Content may be empty when attachments are present — "at least
	// text OR attachments" is enforced by logic.ValidateSendContent.
	Attachments []common.FileRef `json:"attachments,omitempty"`
	// SenderAddressId overrides the sending identity on a sending-platform
	// email connection: a contact address id on the connection's sender
	// domain (GET /connections/:id/senders). Selection order without it: the
	// conversation's pinned sender → the acting user's own address on the
	// domain → the connection's default. Ignored on channels without sender
	// domains; an address off the domain fails with 400 sender_not_found.
	SenderAddressId string `json:"sender_address_id,omitempty"`
	// ToneProfileId records the tone a draft was written in. Stored by Draft;
	// Send ignores it.
	ToneProfileId string `json:"tone_profile_id,omitempty"`
	// Signature picks the email signature: "default" or empty for the default
	// that applies (the mailbox's, then the sender's own, then the
	// organisation's), "none" for no signature, or a signature id. The
	// signature is added below the body at send; it is never part of Content.
	// Ignored on every channel but email.
	Signature string `json:"signature,omitempty"`
	// Template sends a stored message template instead of Content: its id or
	// its key. The template is rendered with Variables at this moment and the
	// result is stored on the message like any content, so a later edit of
	// the template never changes what was sent. Subject, when empty, is the
	// template's. A send with a template carries no Content of its own.
	Template string `json:"template,omitempty" validate:"max=100"`
	// Variables are the names the template's Liquid reads:
	// `{{ contact.first_name }}` reads variables.contact.first_name. Ignored
	// without Template.
	Variables map[string]any `json:"variables,omitempty"`
	// Unsubscribe asks for an unsubscribe link: "link" gives the email a link
	// of its own that records an opt-out in the contact's permission ledger,
	// "none" or empty gives it none. The link replaces every
	// conversationmodel.UnsubscribeUrlPlaceholder in the body (what
	// `{{ unsubscribe_url }}` renders to), goes into a footer line when the
	// body has none, and into the List-Unsubscribe headers where the mailbox
	// can set them. Email only, to exactly one recipient: anything else is
	// refused with 400 unsubscribe_not_possible.
	Unsubscribe string `json:"unsubscribe,omitempty" validate:"omitempty,oneof=none link"`
	// Purpose is why the message is sent (transactional, service, sales,
	// marketing, newsletter): the recipient's consent is checked for it and
	// the message keeps it. Empty takes the template's purpose, else none,
	// and then only an all-purpose opt-out stops the send. Transactional mail
	// skips consent and cannot carry an unsubscribe link. Unknown values fail
	// with 400 purpose_unknown.
	Purpose conversationmodel.Purpose `json:"purpose,omitempty" validate:"max=32"`
	// Layout wraps the body in a stored layout (a message template of kind
	// "layout") when the email is sent: its id or its key, "none" or empty
	// for no layout. The content stays as written; the message keeps a
	// snapshot of the layout that went out. Ignored on every channel but
	// email.
	Layout string `json:"layout,omitempty" validate:"max=100"`
	// IsAutomated marks a message an engine sends without a person pressing
	// send (a sequence step, a scheduled follow-up). The message keeps the
	// mark, and a conversation tag set skips such messages unless it sets
	// include_automated. Leave it false for a send a person made.
	IsAutomated bool `json:"is_automated,omitempty"`
}

// UpdateDraftRequest edits a status=draft message — full replacement of the
// editable surface (PUT semantics), the addressing MODE stays immutable (a
// reply draft cannot become an originate draft). To/Cc/Bcc replace the draft's
// recipients PRESENCE-based: any group present in the JSON (including an
// explicit empty `[]` — a clear) replaces the stored set from exactly the
// provided groups; all three absent keeps the stored recipients. Email
// contact-address drafts only — room drafts address their venue, not people.
// Subject applies only while the draft's conversation is itself status=draft
// (mirroring Send, where subject is originate-only); Attachments replace the
// draft's attachment rows (files pre-uploaded to storage like
// SendMessageRequest).
type UpdateDraftRequest struct {
	To  []conversationmodel.Recipient `json:"to,omitempty"`
	Cc  []conversationmodel.Recipient `json:"cc,omitempty"`
	Bcc []conversationmodel.Recipient `json:"bcc,omitempty"`
	// Subject is the draft's subject after this edit. Absent keeps what is stored;
	// an empty string clears it.
	Subject     *string                          `json:"subject,omitempty"`
	Content     []conversationmodel.ContentBlock `json:"content"`
	Attachments []common.FileRef                 `json:"attachments,omitempty"`
	// ExpectedUpdatedAt is the updated_at the editor last saw. When set, a row
	// that has moved on since fails with 409 draft_conflict instead of being
	// overwritten; absent means last write wins.
	ExpectedUpdatedAt *time.Time `json:"expected_updated_at,omitempty"`
	// IsQuoteRemoved takes the quoted previous message off (true) or puts it back
	// on (false) this reply. Absent keeps the stored choice.
	IsQuoteRemoved *bool `json:"is_quote_removed,omitempty"`
	// ToneProfileId replaces the tone recorded on the draft. Absent keeps it.
	ToneProfileId *string `json:"tone_profile_id,omitempty"`
	// Signature replaces the draft's signature choice: "default", "none" or a
	// signature id (see SendMessageRequest.Signature). Absent keeps it.
	Signature *string `json:"signature,omitempty"`
	// Unsubscribe replaces the draft's unsubscribe choice: "none" or "link"
	// (see SendMessageRequest.Unsubscribe). Absent keeps it.
	Unsubscribe *string `json:"unsubscribe,omitempty" validate:"omitempty,oneof=none link"`
	// Purpose replaces the draft's purpose (see SendMessageRequest.Purpose);
	// empty clears it. Absent keeps it.
	Purpose *conversationmodel.Purpose `json:"purpose,omitempty" validate:"omitempty,max=32"`
	// Layout replaces the draft's layout: "none", or a layout's id or key (see
	// SendMessageRequest.Layout). Absent keeps it.
	Layout *string `json:"layout,omitempty" validate:"omitempty,max=100"`
	// VersionKind says what this edit is in the draft's history: edited (the
	// default), redrafted or restored.
	VersionKind conversationmodel.MessageDraftVersionKind `json:"version_kind,omitempty"`
	// Instruction is the reviewer's prompt behind a redraft.
	Instruction string `json:"instruction,omitempty"`
	// SourceVersion is the version a restore copies from.
	SourceVersion int `json:"source_version,omitempty"`
}

// GetDraftVersionsResponse is a draft's history, oldest first, plus what changed
// between what was proposed and the latest version.
type GetDraftVersionsResponse struct {
	Data    []conversationmodel.MessageDraftVersion `json:"data"`
	Changes []conversationmodel.MessageDraftChange  `json:"changes"`
}

// GetManyMessagesQuery pages a conversation's messages; list order is
// occurred_at (when it was said), not created_at.
type GetManyMessagesQuery struct {
	Direction *string `json:"direction" form:"direction" db:"direction"`
	Status    *string `json:"status" form:"status" db:"status"`
	common.Pagination
	common.Sorting
}

type GetManyMessagesResponse struct {
	Meta common.ResponseMeta         `json:"meta"`
	Data []conversationmodel.Message `json:"data"`
}
