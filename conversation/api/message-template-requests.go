package conversationapi

import (
	"go.proteos.ai/model/common"
	conversationmodel "go.proteos.ai/model/conversation"
)

// CreateMessageTemplateRequest creates one template. Html or Text is
// required. Text left empty is derived from Html. Kind defaults to message.
// OwnedById empty makes it the organisation's. Key empty leaves it unnamed.
type CreateMessageTemplateRequest struct {
	Key         string                                `json:"key,omitempty" validate:"max=100"`
	Name        string                                `json:"name" validate:"required,max=120"`
	Description string                                `json:"description,omitempty" validate:"max=500"`
	Kind        conversationmodel.MessageTemplateKind `json:"kind,omitempty"`
	Channel     conversationmodel.Channel             `json:"channel,omitempty" validate:"max=32"`
	Language    string                                `json:"language,omitempty" validate:"max=16"`
	Purpose     conversationmodel.Purpose             `json:"purpose,omitempty" validate:"max=32"`
	Tags        []string                              `json:"tags,omitempty" validate:"max=20,dive,min=1,max=40"`
	Subject     string                                `json:"subject,omitempty" validate:"max=300"`
	Html        string                                `json:"html,omitempty" validate:"max=100000"`
	Text        string                                `json:"text,omitempty" validate:"max=20000"`
	OwnedById   string                                `json:"owned_by_id,omitempty" validate:"max=36"`
	ModuleSlug  string                                `json:"module_slug,omitempty" validate:"max=100"`
	IsArchived  *bool                                 `json:"is_archived,omitempty"`
}

// UpdateMessageTemplateRequest changes a template in place; absent fields
// keep what is stored. Text sent empty goes back to being derived from the
// html. OwnedById sent empty hands the template to the organisation. Key sent
// empty takes the name away.
type UpdateMessageTemplateRequest struct {
	Key         *string                                `json:"key,omitempty" validate:"omitempty,max=100"`
	Name        *string                                `json:"name,omitempty" validate:"omitempty,min=1,max=120"`
	Description *string                                `json:"description,omitempty" validate:"omitempty,max=500"`
	Kind        *conversationmodel.MessageTemplateKind `json:"kind,omitempty"`
	Channel     *conversationmodel.Channel             `json:"channel,omitempty" validate:"omitempty,max=32"`
	Language    *string                                `json:"language,omitempty" validate:"omitempty,max=16"`
	Purpose     *conversationmodel.Purpose             `json:"purpose,omitempty" validate:"omitempty,max=32"`
	Tags        *[]string                              `json:"tags,omitempty" validate:"omitempty,max=20,dive,min=1,max=40"`
	Subject     *string                                `json:"subject,omitempty" validate:"omitempty,max=300"`
	Html        *string                                `json:"html,omitempty" validate:"omitempty,max=100000"`
	Text        *string                                `json:"text,omitempty" validate:"omitempty,max=20000"`
	OwnedById   *string                                `json:"owned_by_id,omitempty" validate:"omitempty,max=36"`
	IsArchived  *bool                                  `json:"is_archived,omitempty"`
}

// GetManyMessageTemplatesQuery filters the org's templates. OwnedById is one
// person's; IsOrganisation true is the organisation's own (no owner), false
// is everyone's personal ones. Channel matches templates written for that
// channel and those written for any. Search matches the name, the key and
// the description. Archived templates are left out unless IsArchived is set.
type GetManyMessageTemplatesQuery struct {
	Kind           *string `json:"kind" form:"kind" db:"kind"`
	Channel        *string `json:"channel" form:"channel"`
	Language       *string `json:"language" form:"language" db:"language"`
	ModuleSlug     *string `json:"module_slug" form:"module_slug" db:"module_slug"`
	Tag            *string `json:"tag" form:"tag"`
	Search         *string `json:"search" form:"search"`
	OwnedById      *string `json:"owned_by_id" form:"owned_by_id"`
	IsOrganisation *bool   `json:"is_organisation" form:"is_organisation"`
	IsArchived     *bool   `json:"is_archived" form:"is_archived"`
	common.Pagination
	common.Sorting
}

type GetManyMessageTemplatesResponse struct {
	Meta common.ResponseMeta                 `json:"meta"`
	Data []conversationmodel.MessageTemplate `json:"data"`
}

// RenderMessageTemplateRequest fills in a template's variables and answers
// what a send of it would put on the wire. Template names a stored template
// by id or key; without it Subject, Html and Text are the template itself (an
// unsaved one, or a sequence step's copy).
//
// Variables are the names the Liquid reads: `{{ contact.first_name }}` reads
// variables.contact.first_name. A name that is not there renders empty.
//
// The answer also carries the signature an email would get, picked as a send
// picks it: Signature is "default" or empty for the default that applies to
// ConnectionId, OwnedById and IsReply, "none", or a signature id.
type RenderMessageTemplateRequest struct {
	Template     string         `json:"template,omitempty" validate:"max=100"`
	Subject      string         `json:"subject,omitempty" validate:"max=300"`
	Html         string         `json:"html,omitempty" validate:"max=100000"`
	Text         string         `json:"text,omitempty" validate:"max=20000"`
	Variables    map[string]any `json:"variables,omitempty"`
	Signature    string         `json:"signature,omitempty" validate:"max=36"`
	ConnectionId string         `json:"connection_id,omitempty" validate:"max=36"`
	OwnedById    string         `json:"owned_by_id,omitempty" validate:"max=36"`
	IsReply      bool           `json:"is_reply,omitempty"`
	// Layout names the layout the email would be sent in (its id or key);
	// "none" or empty for none. The response carries it beside the rendered
	// body, which is returned without it.
	Layout string `json:"layout,omitempty" validate:"max=100"`
}

// RenderMessageTemplateResponse is the rendered template and the signature
// that would go below it; Signature is null when none applies.
type RenderMessageTemplateResponse struct {
	conversationmodel.RenderedMessageTemplate
	Signature *conversationmodel.MessageSignature `json:"signature"`
	// Layout is the frame the email would go out in, `{{ content }}` marking
	// where the body and the signature go; null without one.
	Layout *conversationmodel.MessageLayout `json:"layout"`
}
