package conversationmodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// MessageTemplate is a reusable message, or a reusable piece of one. Its
// subject, html and text are Liquid templates: `{{ contact.first_name }}` is
// filled in from the variables a render or a send passes.
//
// A template is copied into what uses it (a sequence step, a reply), never
// referenced from it: editing the library must not change what a running
// journey sends. The one exception is a send that names a template, which
// renders it at that moment.
//
// A template belongs to one person (OwnedBy) or, with OwnedBy nil, to the
// organisation.
type MessageTemplate struct {
	Id    string `json:"id"`
	OrgId string `json:"org_id"`
	// Key names the template for modules and workflows; empty for one made
	// by hand that nothing refers to. Unique in the organisation when set.
	Key         string              `json:"key,omitempty" sortable:""`
	Name        string              `json:"name" sortable:""`
	Description string              `json:"description,omitempty"`
	Kind        MessageTemplateKind `json:"kind" sortable:""`
	// Channel is the one channel the template is written for; empty for any.
	Channel Channel `json:"channel,omitempty" sortable:""`
	// Language is the language the template is written in (a BCP 47 tag such
	// as "de" or "en-GB"); empty when not said.
	Language string `json:"language,omitempty" sortable:""`
	// Purpose is why messages from this template are sent; a send of it
	// that names no purpose of its own takes this one. Empty when not said.
	Purpose Purpose  `json:"purpose,omitempty" sortable:""`
	Tags    []string `json:"tags"`
	// Subject is the subject line. A snippet has none.
	Subject string `json:"subject,omitempty"`
	// Html is the rich body, sanitized like every stored email html block,
	// with its Liquid kept as written. Empty for a text-only template.
	Html string `json:"html"`
	// Text is the plain body. Derived from Html unless IsTextCustom.
	Text         string `json:"text"`
	IsTextCustom bool   `json:"is_text_custom"`
	// OwnedBy is the person the template belongs to; nil for the organisation.
	OwnedBy *common.UserRef `json:"owned_by,omitempty"`
	// ModuleSlug attributes the template to the module that deployed it;
	// empty for one made by hand.
	ModuleSlug string         `json:"module_slug,omitempty"`
	IsArchived bool           `json:"is_archived" sortable:""`
	CreatedAt  time.Time      `json:"created_at" sortable:""`
	CreatedBy  common.UserRef `json:"created_by"`
	UpdatedAt  time.Time      `json:"updated_at" sortable:""`
	UpdatedBy  common.UserRef `json:"updated_by"`
}

// RenderedMessageTemplate is a template with its variables filled in: what a
// send of it stores and puts on the wire.
type RenderedMessageTemplate struct {
	Subject string `json:"subject"`
	// Html is the html part as a send stores it: sanitized, with the editor's
	// look when it was written without one. Empty for a text-only template.
	Html string `json:"html"`
	// Text is the text part: the template's own text when it has one, else
	// derived from Html.
	Text string `json:"text"`
}
