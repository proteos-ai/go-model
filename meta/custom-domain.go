package metamodel

import (
	"time"

	"go.proteos.ai/model/common"
)

// CustomDomain binds a customer-owned hostname (pages.customer.com) to an
// org so the org's PUBLIC pages are served under it, with a certificate the
// platform provisions once the customer has proved control of the hostname.
//
// The customer adds two DNS records (DnsRecords): a routing record pointing
// the hostname at the platform's custom-domains frontend, and an ownership
// record — the Certificate-Manager DNS-authorization CNAME, unique per claim,
// which both proves control of the zone and lets Google issue and renew the
// certificate. Verification (on demand or by the background sweep) evaluates
// the three Checks; Status is derived from them (see logic.DeriveCustomDomainStatus)
// and stored so lists and the sweep can filter on it.
//
// Keyed by (org_id, hostname). A hostname may be claimed by several orgs
// while pending (each with its own ownership record) but is active in at most
// one — the partial unique index on active hostnames is the tie-breaker.
type CustomDomain struct {
	Hostname string `json:"hostname" sortable:""`
	OrgId    string `json:"org_id" sortable:""`
	// RootPageSlug is the public page served at the hostname's root path.
	// Optional: a domain without one serves only /<slug> paths.
	RootPageSlug string             `json:"root_page_slug,omitempty" sortable:""`
	Status       CustomDomainStatus `json:"status" sortable:""`
	// DnsRecords are the records the customer must create, exactly as shown
	// to them (the UI renders, never computes): one routing, one ownership.
	DnsRecords []DnsRecord        `json:"dns_records"`
	Checks     CustomDomainChecks `json:"checks"`
	// VerificationStartedAt starts the pending clock: a domain still not
	// active after the pending TTL flips to failed (polling stops). A manual
	// verify restarts the clock.
	VerificationStartedAt time.Time `json:"verification_started_at" sortable:""`
	// CheckedAt is when the checks were last evaluated (also the sweep's
	// claim stamp). Nil until the first verification.
	CheckedAt *time.Time `json:"checked_at,omitempty" sortable:""`
	// ActivatedAt is when the domain first became active; nil until then. A
	// domain that has been active never times out — its cert is kept while
	// a check is temporarily failing.
	ActivatedAt *time.Time `json:"activated_at,omitempty" sortable:""`
	// CertificateExpiresAt mirrors the managed certificate's expiry (Google
	// renews it; a renewal failure surfaces on the certificate check).
	CertificateExpiresAt *time.Time     `json:"certificate_expires_at,omitempty" sortable:""`
	CreatedAt            time.Time      `json:"created_at" sortable:""`
	CreatedBy            common.UserRef `json:"created_by" sortable:""`
	UpdatedAt            time.Time      `json:"updated_at" sortable:""`
	UpdatedBy            common.UserRef `json:"updated_by" sortable:""`
}

// CustomDomainStatus is the domain's lifecycle, derived from its checks.
//
//   - pending: waiting for the customer's records and/or the certificate.
//   - active:  routing, ownership and certificate all ok — the hostname serves.
//   - failed:  the certificate failed (Google's reason on the check) or the
//     domain never became active within the pending TTL. The sweep stops
//     polling; a manual verify restarts the clock and re-provisions.
type CustomDomainStatus string

const (
	CustomDomainStatusPending CustomDomainStatus = "pending"
	CustomDomainStatusActive  CustomDomainStatus = "active"
	CustomDomainStatusFailed  CustomDomainStatus = "failed"
)

// SupportedCustomDomainStatuses is the accepted set (validated in logic, no
// database CHECK).
var SupportedCustomDomainStatuses = []CustomDomainStatus{CustomDomainStatusPending, CustomDomainStatusActive, CustomDomainStatusFailed}

// CustomDomainCheckStatus is one check's outcome.
type CustomDomainCheckStatus string

const (
	CustomDomainCheckPending CustomDomainCheckStatus = "pending"
	CustomDomainCheckOk      CustomDomainCheckStatus = "ok"
	CustomDomainCheckFailed  CustomDomainCheckStatus = "failed"
)

// CustomDomainCheck is the last evaluation of one check: its outcome, a
// human-readable message (why it failed, or what is still missing) and when
// it ran.
type CustomDomainCheck struct {
	Status    CustomDomainCheckStatus `json:"status"`
	Message   string                  `json:"message,omitempty"`
	CheckedAt *time.Time              `json:"checked_at,omitempty"`
}

// CustomDomainChecks are the three gates a domain passes to become active.
//
//   - routing:     the hostname resolves to the custom-domains frontend.
//   - ownership:   the DNS-authorization CNAME is visible and points at THIS
//     claim's target.
//   - certificate: Google reports the managed certificate ACTIVE.
type CustomDomainChecks struct {
	Routing     CustomDomainCheck `json:"routing"`
	Ownership   CustomDomainCheck `json:"ownership"`
	Certificate CustomDomainCheck `json:"certificate"`
}

// DnsRecordPurpose says which of the two customer records a DnsRecord is.
type DnsRecordPurpose string

const (
	DnsRecordPurposeRouting   DnsRecordPurpose = "routing"
	DnsRecordPurposeOwnership DnsRecordPurpose = "ownership"
)

// DnsRecord is one record the customer creates in their zone. Name and Data
// are fully qualified (trailing dot) so they paste into any DNS console.
type DnsRecord struct {
	Purpose DnsRecordPurpose `json:"purpose"`
	Name    string           `json:"name"`
	// Type is CNAME, or A for an apex hostname's routing record (an apex
	// cannot carry a CNAME).
	Type string `json:"type"`
	Data string `json:"data"`
}
