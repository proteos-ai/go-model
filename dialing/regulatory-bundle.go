package dialingmodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// RegulatoryBundleStatus is where a regulatory bundle is in the phone
// provider's review, as the provider reports it.
type RegulatoryBundleStatus string

const (
	// RegulatoryBundleStatusDraft: created at the provider and not handed to
	// its reviewers. A bundle is in draft only while it is being submitted.
	RegulatoryBundleStatusDraft RegulatoryBundleStatus = "draft"
	// RegulatoryBundleStatusPendingReview: submitted, no reviewer has it yet.
	RegulatoryBundleStatusPendingReview RegulatoryBundleStatus = "pending_review"
	RegulatoryBundleStatusInReview      RegulatoryBundleStatus = "in_review"
	// RegulatoryBundleStatusApproved: numbers of the bundle's country and
	// number type can be bought with it.
	RegulatoryBundleStatusApproved RegulatoryBundleStatus = "approved"
	// RegulatoryBundleStatusRejected: RejectionReason says why.
	RegulatoryBundleStatusRejected RegulatoryBundleStatus = "rejected"
)

// RegulatoryBundle is one regulatory verification of an organization at the
// phone provider: who will use the numbers of one type in one country, their
// address and the documents that prove both. The platform submits it on the
// organization's behalf, inside the account of the organization's platform
// phone connection, and the provider's reviewers approve or reject it. A
// number whose country asks for verification is bought with an approved
// bundle of that country and number type.
//
// It holds what was submitted, without the bytes of the documents: those go
// to the provider and are kept nowhere on the platform.
type RegulatoryBundle struct {
	Id    string `json:"id"`
	OrgId string `json:"org_id"`
	// PhoneConnectionId is the platform phone connection whose account the
	// bundle lives in.
	PhoneConnectionId string `json:"phone_connection_id"`
	Name              string `json:"name" sortable:""`
	// Country is the ISO 3166-1 alpha-2 country the bundle is for.
	Country     string                `json:"country"`
	NumberType  PhoneNumberType       `json:"number_type"`
	EndUserType RegulatoryEndUserType `json:"end_user_type"`
	// Email is where the provider writes about the review.
	Email  string                 `json:"email"`
	Status RegulatoryBundleStatus `json:"status"`
	// RejectionReason is the provider's own reason for a rejection, "" for
	// every other status and when the provider gave none.
	RejectionReason string `json:"rejection_reason"`
	// ExternalBundleId is the provider's id of the bundle (Twilio Bundle
	// SID), ExternalRegulationId of the regulation it answers, and
	// ExternalAddressId of the address put on file with it.
	ExternalBundleId     string               `json:"external_bundle_id"`
	ExternalRegulationId string               `json:"external_regulation_id"`
	ExternalAddressId    string               `json:"external_address_id"`
	Address              RegulatoryAddress    `json:"address"`
	EndUsers             []RegulatoryEndUser  `json:"end_users"`
	Documents            []RegulatoryDocument `json:"documents"`
	CreatedAt            time.Time            `json:"created_at" sortable:""`
	CreatedBy            common.UserRef       `json:"created_by"`
	UpdatedAt            time.Time            `json:"updated_at" sortable:""`
	UpdatedBy            common.UserRef       `json:"updated_by"`
}

// RegulatoryAddress is the end user's postal address, as it is put on file
// at the provider and as the proof of address must show it.
type RegulatoryAddress struct {
	// CustomerName is the person or business at the address.
	CustomerName    string `json:"customer_name"`
	Street          string `json:"street"`
	StreetSecondary string `json:"street_secondary"`
	City            string `json:"city"`
	// AdministrativeArea is the state, province or region.
	AdministrativeArea string `json:"administrative_area"`
	PostalCode         string `json:"postal_code"`
	// Country is the ISO 3166-1 alpha-2 country of the address.
	Country string `json:"country"`
}

// RegulatoryEndUser is one end user of a bundle as it was submitted.
type RegulatoryEndUser struct {
	// Type is the kind of end user the regulation asked for (business,
	// individual).
	Type string `json:"type"`
	// Attributes are the regulation's fields, by their key.
	Attributes map[string]any `json:"attributes"`
	// ExternalEndUserId is the provider's id of the end user.
	ExternalEndUserId string `json:"external_end_user_id"`
}

// RegulatoryDocument is one supporting document of a bundle as it was
// submitted, without its file.
type RegulatoryDocument struct {
	// Type is the kind of document (commercial_registrar_excerpt).
	Type string `json:"type"`
	// Attributes are the regulation's fields for the document, by their key.
	Attributes map[string]any `json:"attributes"`
	// FileName, ContentType and SizeBytes describe the file that was sent
	// with it; all empty for a document without a file.
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	// ExternalDocumentId is the provider's id of the document.
	ExternalDocumentId string `json:"external_document_id"`
}
