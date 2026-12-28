package dialingmodel

// PhoneNumberType is the kind of a phone number, which decides where it can
// be bought and what its country asks of whoever holds it.
type PhoneNumberType string

const (
	PhoneNumberTypeLocal    PhoneNumberType = "local"
	PhoneNumberTypeMobile   PhoneNumberType = "mobile"
	PhoneNumberTypeTollFree PhoneNumberType = "toll_free"
)

// PhoneNumberAddressRequirement says whose address a number's holder must
// have on file with the provider, in the provider's words.
type PhoneNumberAddressRequirement string

const (
	PhoneNumberAddressRequirementNone PhoneNumberAddressRequirement = "none"
	// Any: an address anywhere.
	PhoneNumberAddressRequirementAny PhoneNumberAddressRequirement = "any"
	// Local: an address in the number's country.
	PhoneNumberAddressRequirementLocal PhoneNumberAddressRequirement = "local"
	// Foreign: an address outside the number's country.
	PhoneNumberAddressRequirementForeign PhoneNumberAddressRequirement = "foreign"
)

// AvailablePhoneNumber is a number the phone provider has for sale. It is
// never stored: a search lists what is for sale at that moment.
type AvailablePhoneNumber struct {
	// PhoneNumber is the number in E.164.
	PhoneNumber  string `json:"phone_number"`
	FriendlyName string `json:"friendly_name"`
	// Country is the number's ISO 3166-1 alpha-2 country.
	Country    string          `json:"country"`
	NumberType PhoneNumberType `json:"number_type"`
	// Locality and AdministrativeArea are the town and the state or province
	// the number belongs to, where the provider knows them.
	Locality           string `json:"locality"`
	AdministrativeArea string `json:"administrative_area"`
	PostalCode         string `json:"postal_code"`
	IsVoiceEnabled     bool   `json:"is_voice_enabled"`
	IsSmsEnabled       bool   `json:"is_sms_enabled"`
	IsMmsEnabled       bool   `json:"is_mms_enabled"`
	// AddressRequirement is the address the provider wants on file before it
	// sells the number.
	AddressRequirement PhoneNumberAddressRequirement `json:"address_requirement"`
}

// RegulatoryEndUserType is who will use a number, as regulations tell them
// apart.
type RegulatoryEndUserType string

const (
	RegulatoryEndUserTypeIndividual RegulatoryEndUserType = "individual"
	RegulatoryEndUserTypeBusiness   RegulatoryEndUserType = "business"
)

// RegulatoryRequirements is what one country asks of one kind of end user
// before a number of one type may be held there, as the phone provider's
// regulation states it. Nothing in it is written by the platform: a form is
// rendered from it, so a country the provider adds rules for needs no code.
//
// A country that asks for nothing has requirements with no end users and no
// supporting documents.
type RegulatoryRequirements struct {
	// ExternalRegulationId is the provider's id of the regulation.
	ExternalRegulationId string                `json:"external_regulation_id"`
	Name                 string                `json:"name"`
	Country              string                `json:"country"`
	NumberType           PhoneNumberType       `json:"number_type"`
	EndUserType          RegulatoryEndUserType `json:"end_user_type"`
	// EndUsers are the end users to describe, each with the fields to fill.
	EndUsers []RegulatoryEndUserRequirement `json:"end_users"`
	// SupportingDocuments is a list of alternatives: the documents of any one
	// inner list satisfy the regulation. Each entry of an inner list is one
	// proof to give.
	SupportingDocuments [][]RegulatoryDocumentRequirement `json:"supporting_documents"`
	// IsAddressRequired: one of the proofs is a proof of address, so an
	// address has to be given with the documents.
	IsAddressRequired bool `json:"is_address_required"`
}

// RegulatoryField is one attribute to fill in.
type RegulatoryField struct {
	// Key is the attribute's name in the submitted attributes.
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// IsRequired: the provider states a rule for the field. Constraint is
	// that rule in the provider's own notation, for reference.
	IsRequired bool   `json:"is_required"`
	Constraint string `json:"constraint"`
}

// RegulatoryEndUserRequirement is one end user to describe.
type RegulatoryEndUserRequirement struct {
	// Key is the provider's name of the requirement (business_info).
	Key  string `json:"key"`
	Name string `json:"name"`
	// Type is the kind of end user to submit (business, individual).
	Type   string            `json:"type"`
	Fields []RegulatoryField `json:"fields"`
}

// RegulatoryDocumentRequirement is one proof the regulation asks for, and the
// kinds of document that give it.
type RegulatoryDocumentRequirement struct {
	// Key is the provider's name of the requirement
	// (business_address_proof_info).
	Key               string                       `json:"key"`
	Name              string                       `json:"name"`
	Description       string                       `json:"description"`
	AcceptedDocuments []RegulatoryAcceptedDocument `json:"accepted_documents"`
}

// RegulatoryAcceptedDocument is one kind of document that gives a proof.
type RegulatoryAcceptedDocument struct {
	// Type is the kind of document to submit (commercial_registrar_excerpt).
	Type   string            `json:"type"`
	Name   string            `json:"name"`
	Fields []RegulatoryField `json:"fields"`
	// IsAddressProof: the document proves the address given with the
	// bundle. The platform links the two; there is no field to fill for it.
	IsAddressProof bool `json:"is_address_proof"`
}
