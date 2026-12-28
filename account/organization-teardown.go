package accountmodel

import "time"

// OrganizationTeardownStage is how far the deletion of an organization is.
type OrganizationTeardownStage string

const (
	// Closing: the org is being closed to its members and API keys.
	OrganizationTeardownStageClosing OrganizationTeardownStage = "closing"
	// Purging: the services are deleting the org's data.
	OrganizationTeardownStagePurging OrganizationTeardownStage = "purging"
	// Removing: account-service is deleting its own rows and the org.
	OrganizationTeardownStageRemoving OrganizationTeardownStage = "removing"
	// Done: the org is gone.
	OrganizationTeardownStageDone OrganizationTeardownStage = "done"
)

// OrganizationTeardownServiceState is where one service's purge stands.
type OrganizationTeardownServiceState string

const (
	OrganizationTeardownServicePending OrganizationTeardownServiceState = "pending"
	OrganizationTeardownServicePurging OrganizationTeardownServiceState = "purging"
	OrganizationTeardownServiceDone    OrganizationTeardownServiceState = "done"
)

// OrganizationTeardownService is one service the teardown asks to delete the
// org's data. LastError is the failure of its latest call, "" after a call
// that worked; the teardown keeps calling a failing service.
type OrganizationTeardownService struct {
	Name      string                           `json:"name"`
	State     OrganizationTeardownServiceState `json:"state"`
	LastError string                           `json:"last_error,omitempty"`
}

// OrganizationTeardown is the state of one organization's deletion.
type OrganizationTeardown struct {
	OrgId string                    `json:"org_id"`
	Stage OrganizationTeardownStage `json:"stage"`
	// LastError is the failure of the current stage's latest attempt in
	// account-service itself, "" when it has none.
	LastError string                        `json:"last_error,omitempty"`
	Services  []OrganizationTeardownService `json:"services"`
	StartedAt time.Time                     `json:"started_at"`
	ClosedAt  *time.Time                    `json:"closed_at,omitempty"`
	// SecondPurgeAt is when the services are asked to delete the org's data
	// once more, for what reached them after the teardown: usage is published
	// up to 30 seconds after it was counted, and a token issued before the
	// org was closed is counted until it expires. Unset when none is planned.
	SecondPurgeAt *time.Time `json:"second_purge_at,omitempty"`
}
