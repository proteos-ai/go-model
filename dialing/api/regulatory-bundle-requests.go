package dialingapi

import (
	dialingmodel "go.proteos.ai/model/dialing"
)

// GetRegulatoryRequirementsRequest is the query that asks what a country
// wants before a number of one type may be held there (GET
// /phone-connections/:id/regulatory-requirements). Platform connections only.
type GetRegulatoryRequirementsRequest struct {
	Country    string                       `json:"country" form:"country" validate:"required,len=2,alpha"`
	NumberType dialingmodel.PhoneNumberType `json:"number_type" form:"number_type" validate:"required,oneof=local mobile toll_free"`
	// EndUserType narrows to one kind of end user; without it the answer has
	// one entry per kind the provider has a regulation for.
	EndUserType dialingmodel.RegulatoryEndUserType `json:"end_user_type,omitempty" form:"end_user_type" validate:"omitempty,oneof=individual business"`
}

// GetRegulatoryRequirementsResponse is what the country asks for: one entry
// per kind of end user. An entry with no end users and no supporting
// documents asks for nothing, and no bundle is needed for it.
type GetRegulatoryRequirementsResponse struct {
	Data []dialingmodel.RegulatoryRequirements `json:"data"`
}

// CreateRegulatoryBundleRequest submits a regulatory verification (POST
// /phone-connections/:id/regulatory-bundles).
//
// The request is multipart/form-data: a part named "data" carries this
// object as JSON, and every document that has a file names the part its file
// arrives in (File). The types of end users and documents, and the keys of
// their attributes, are the ones the regulatory requirements of the same
// country, number type and end user type list.
type CreateRegulatoryBundleRequest struct {
	Name        string                             `json:"name" validate:"required,max=255"`
	Country     string                             `json:"country" validate:"required,len=2,alpha"`
	NumberType  dialingmodel.PhoneNumberType       `json:"number_type" validate:"required,oneof=local mobile toll_free"`
	EndUserType dialingmodel.RegulatoryEndUserType `json:"end_user_type" validate:"required,oneof=individual business"`
	// Email is where the provider writes about the review.
	Email     string                            `json:"email" validate:"required,email,max=255"`
	Address   dialingmodel.RegulatoryAddress    `json:"address"`
	EndUsers  []CreateRegulatoryEndUserRequest  `json:"end_users" validate:"required,min=1,max=5,dive"`
	Documents []CreateRegulatoryDocumentRequest `json:"documents" validate:"max=10,dive"`
}

type CreateRegulatoryEndUserRequest struct {
	Type       string         `json:"type" validate:"required,max=64"`
	Attributes map[string]any `json:"attributes"`
}

type CreateRegulatoryDocumentRequest struct {
	Type       string         `json:"type" validate:"required,max=64"`
	Attributes map[string]any `json:"attributes"`
	// File is the name of the multipart part that carries the document's
	// file; "" for a document without one.
	File string `json:"file,omitempty" validate:"omitempty,max=64"`
}

// GetManyRegulatoryBundlesResponse lists the regulatory bundles of a phone
// connection, newest first. There are few: no paging.
type GetManyRegulatoryBundlesResponse struct {
	Data []dialingmodel.RegulatoryBundle `json:"data"`
}
