package dialingmodel

import (
	"time"

	"go.proteos.ai/model/common"
	conversationapi "go.proteos.ai/model/conversation/api"
)

// PhoneProvider is whose phone network a phone connection uses.
type PhoneProvider string

const PhoneProviderTwilio PhoneProvider = "twilio"

// PhoneCredentialOwner is whose account at the phone provider a phone
// connection runs on, and so who the provider bills for it. The same two
// values tag usage (the credential_owner dimension).
type PhoneCredentialOwner string

const (
	// PhoneCredentialOwnerCustomer: the organization connected its own
	// provider account with its account id and auth token.
	PhoneCredentialOwnerCustomer PhoneCredentialOwner = "customer"
	// PhoneCredentialOwnerPlatform: the account is a subaccount the platform
	// created for the organization under its own provider account. The
	// organization never sees a credential, and the platform is billed.
	PhoneCredentialOwnerPlatform PhoneCredentialOwner = "platform"
)

// PhoneSuspensionReason is why the provider account of a phone connection
// was suspended.
type PhoneSuspensionReason string

const (
	// PhoneSuspensionReasonDailySpendLimit: the account spent more in one day
	// than the platform lets an account of its own spend.
	PhoneSuspensionReasonDailySpendLimit PhoneSuspensionReason = "daily_spend_limit"
)

// PhoneConnection is an organization's account at a phone provider: the
// numbers calls are placed from and arrive on, who rings when one arrives,
// and how calls are recorded. The account is the organization's own, or one
// the platform created for it (CredentialOwner). dialer-service owns the
// connection, its secrets included; the secrets are never part of this model.
//
// conversation-service keeps a connection under the same Id (name, account id
// and the call settings below, no secrets), so that a call's conversation has
// its connection as on every other channel.
type PhoneConnection struct {
	Id       string        `json:"id"`
	OrgId    string        `json:"org_id"`
	Name     string        `json:"name" sortable:""`
	Provider PhoneProvider `json:"provider"`
	// CredentialOwner is whose provider account this is. It is set when the
	// connection is created and never changes. An organization has at most
	// one connection on the platform's account.
	CredentialOwner PhoneCredentialOwner `json:"credential_owner"`
	// ExternalAccountId is the provider's own id of the account (Twilio
	// Account SID; of the subaccount on a platform connection). Every webhook
	// names it; it is how a webhook finds its connection, so one account
	// backs one connection.
	ExternalAccountId string `json:"external_account_id"`
	// Region is where the provider keeps the account's data: ie1 (the
	// default of a customer's account), au1 or us1. A platform connection
	// lives in the region of the platform's account.
	Region string `json:"region"`
	// IsSoftphoneEnabled: the connection can place and take calls in the web
	// app's softphone. False for a connection moved here without one.
	IsSoftphoneEnabled bool `json:"is_softphone_enabled"`
	// IsRecordingEnabled is the recording default of a call; one call may
	// choose otherwise.
	IsRecordingEnabled bool `json:"is_recording_enabled"`
	// IsRealtimeTranscriptionEnabled: calls are transcribed while they run.
	IsRealtimeTranscriptionEnabled bool `json:"is_realtime_transcription_enabled"`
	// RingTimeoutSeconds is how long an inbound call rings our people before
	// it counts as missed.
	RingTimeoutSeconds int            `json:"ring_timeout_seconds"`
	Voicemail          PhoneVoicemail `json:"voicemail"`
	// Routing is who an inbound call rings when the dialed number names
	// nobody of its own. Ignored while IsFallbackRoutingEnabled is false.
	Routing                  conversationapi.PhoneNumberRouting `json:"routing"`
	IsFallbackRoutingEnabled bool                               `json:"is_fallback_routing_enabled"`
	// NumberRouting is who a call to one number rings, keyed by the number in
	// E.164.
	NumberRouting map[string]conversationapi.PhoneNumberRouting `json:"number_routing"`
	// NumberCountries is the ISO country of each number bought through the
	// platform, keyed by the number in E.164. The provider's own list of an
	// account's numbers does not say it. Empty on a customer's connection.
	NumberCountries map[string]string `json:"number_countries"`
	// SuspendedAt is when the platform suspended the connection's provider
	// account, null while it is not suspended. A suspended account places
	// and takes no calls; its numbers stay. Only a platform connection is
	// ever suspended: a customer's own account is not the platform's to stop.
	SuspendedAt *time.Time `json:"suspended_at"`
	// SuspensionReason says why, "" while the account is not suspended.
	SuspensionReason PhoneSuspensionReason `json:"suspension_reason"`
	CreatedAt        time.Time             `json:"created_at" sortable:""`
	CreatedBy        common.UserRef        `json:"created_by"`
	UpdatedAt        time.Time             `json:"updated_at" sortable:""`
	UpdatedBy        common.UserRef        `json:"updated_by"`
}

// PhoneVoicemail is what a caller is offered when nobody takes the call.
type PhoneVoicemail struct {
	IsEnabled bool `json:"is_enabled"`
	// Greeting is read to the caller before the tone.
	Greeting string `json:"greeting"`
	// Language is the language the greeting is read in, e.g. en-US.
	Language string `json:"language"`
	// MaxDurationSeconds is the longest message a caller may leave.
	MaxDurationSeconds int `json:"max_duration_seconds"`
}

// PhoneConnectionSecrets is what the provider trusts a phone connection by.
// It never leaves dialer-service except in the one hand-over that moves a
// connection between services, and is never logged.
type PhoneConnectionSecrets struct {
	// AuthToken is the account's auth token: it signs the provider's webhooks
	// and authorizes every REST call.
	AuthToken string `json:"auth_token"`
	// VoiceKeySid and VoiceKeySecret are the signing key softphone tokens are
	// minted with; TwimlAppSid is the application those calls run through.
	// All three are empty for a connection without softphone.
	VoiceKeySid    string `json:"voice_key_sid,omitempty"`
	VoiceKeySecret string `json:"voice_key_secret,omitempty"`
	TwimlAppSid    string `json:"twiml_app_sid,omitempty"`
	// NumberPreviousApplicationSids is what handled a number before it was
	// connected, by the provider's id of the number: restored on disconnect.
	NumberPreviousApplicationSids map[string]string `json:"number_previous_application_sids,omitempty"`
}
