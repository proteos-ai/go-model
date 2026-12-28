package dialingapi

import (
	"time"

	conversationapi "go.proteos.ai/model/conversation/api"
	dialingmodel "go.proteos.ai/model/dialing"
)

// CreatePhoneConnectionRequest creates a phone connection (POST
// /phone-connections), in one of two ways.
//
// credential_owner customer (the default) connects the organization's own
// Twilio account: the account SID and auth token are required and checked
// against Twilio before anything is stored. Region defaults to ie1.
//
// credential_owner platform takes a name and nothing else: the platform
// creates a Twilio subaccount for the organization under its own account, in
// that account's region. account_sid, auth_token and region must be left out.
type CreatePhoneConnectionRequest struct {
	Name            string                            `json:"name" validate:"required,max=255"`
	CredentialOwner dialingmodel.PhoneCredentialOwner `json:"credential_owner,omitempty" validate:"omitempty,oneof=customer platform"`
	AccountSid      string                            `json:"account_sid,omitempty" validate:"omitempty,max=64"`
	AuthToken       string                            `json:"auth_token,omitempty" validate:"omitempty,max=128"`
	Region          string                            `json:"region,omitempty" validate:"omitempty,oneof=ie1 au1 us1"`
}

// UpdatePhoneConnectionRequest is a partial update; nil leaves a field as is.
type UpdatePhoneConnectionRequest struct {
	Name                           *string                             `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	IsRecordingEnabled             *bool                               `json:"is_recording_enabled,omitempty"`
	IsRealtimeTranscriptionEnabled *bool                               `json:"is_realtime_transcription_enabled,omitempty"`
	RingTimeoutSeconds             *int                                `json:"ring_timeout_seconds,omitempty"`
	Voicemail                      *dialingmodel.PhoneVoicemail        `json:"voicemail,omitempty"`
	Routing                        *conversationapi.PhoneNumberRouting `json:"routing,omitempty"`
	IsFallbackRoutingEnabled       *bool                               `json:"is_fallback_routing_enabled,omitempty"`
}

// GetManyPhoneConnectionsResponse lists the organization's phone connections,
// by name. There are few: no paging.
type GetManyPhoneConnectionsResponse struct {
	Data []dialingmodel.PhoneConnection `json:"data"`
	// IsPlatformAvailable says that this deployment has a provider account
	// of the platform's own, so a connection with credential_owner platform
	// can be created. False where it has none: creating one would answer 501
	// platform_telephony_not_configured.
	IsPlatformAvailable bool `json:"is_platform_available"`
}

// GetManyPhoneNumbersResponse lists the numbers of a phone connection's
// account: whether each is connected to the platform, and who it rings.
type GetManyPhoneNumbersResponse struct {
	Data []conversationapi.PhoneNumber `json:"data"`
}

// UpdatePhoneNumberRequest replaces who one number rings (PUT
// /phone-connections/:id/numbers/:externalId). Empty targets clear it back to
// the connection's routing.
type UpdatePhoneNumberRequest struct {
	Routing conversationapi.PhoneNumberRouting `json:"routing"`
}

// SoftphoneTokenResponse is the grant the web app's softphone registers with
// (POST /phone-connections/:id/softphone-token). It is minted for the caller
// and expires; the softphone asks again before it does.
type SoftphoneTokenResponse struct {
	Token string `json:"token"`
	// Identity is the name the softphone rings under.
	Identity string `json:"identity"`
	// Edge is the provider location the softphone connects through; "" lets
	// it choose.
	Edge      string    `json:"edge"`
	ExpiresAt time.Time `json:"expires_at"`
}

// MovePhoneConnectionRequest moves a phone connection that conversation-service
// still controls into dialer-service (POST /phone-connections/move).
type MovePhoneConnectionRequest struct {
	ConnectionId string `json:"connection_id" validate:"required,max=64"`
}

// PhoneConnectionHandover is a phone connection with its secrets, as one
// service hands it to the other when it moves. Internal routes only.
type PhoneConnectionHandover struct {
	PhoneConnection dialingmodel.PhoneConnection        `json:"phone_connection"`
	Secrets         dialingmodel.PhoneConnectionSecrets `json:"secrets"`
}

// SearchAvailablePhoneNumbersRequest is the query of a search of the numbers
// the provider has for sale (GET /phone-connections/:id/available-numbers).
// Platform connections only.
type SearchAvailablePhoneNumbersRequest struct {
	// Country is the ISO 3166-1 alpha-2 country to search in.
	Country    string                       `json:"country" form:"country" validate:"required,len=2,alpha"`
	NumberType dialingmodel.PhoneNumberType `json:"number_type" form:"number_type" validate:"required,oneof=local mobile toll_free"`
	// AreaCode narrows to one area code. The provider honours it in the US
	// and Canada only; elsewhere use Contains.
	AreaCode string `json:"area_code,omitempty" form:"area_code" validate:"omitempty,numeric,max=8"`
	// Contains is a pattern the number matches: digits, an optional leading
	// +, and * for any one digit (+4930*).
	Contains string `json:"contains,omitempty" form:"contains" validate:"omitempty,max=32"`
	// Limit is how many numbers to return: 20 unless given, 50 at most.
	Limit int `json:"limit,omitempty" form:"limit" validate:"omitempty,min=1,max=50"`
}

// SearchAvailablePhoneNumbersResponse lists numbers for sale, and says what
// the country asks for before one of them can be bought.
type SearchAvailablePhoneNumbersResponse struct {
	Data []dialingmodel.AvailablePhoneNumber `json:"data"`
	// IsRegulatoryBundleRequired: the country's regulation for this type of
	// number asks for an end user or documents, so a number is sold only to a
	// connection with an approved regulatory bundle for the country and type.
	IsRegulatoryBundleRequired bool `json:"is_regulatory_bundle_required"`
	// RegulatoryEndUserTypes are the kinds of end user the provider has a
	// regulation for here: the choices of a verification form.
	RegulatoryEndUserTypes []dialingmodel.RegulatoryEndUserType `json:"regulatory_end_user_types"`
}

// BuyPhoneNumberRequest buys one number into a platform connection and
// connects it (POST /phone-connections/:id/numbers). Country and number type
// are the ones the number was found under: the service finds it there again
// before it buys.
type BuyPhoneNumberRequest struct {
	PhoneNumber string                       `json:"phone_number" validate:"required,e164"`
	Country     string                       `json:"country" validate:"required,len=2,alpha"`
	NumberType  dialingmodel.PhoneNumberType `json:"number_type" validate:"required,oneof=local mobile toll_free"`
}
