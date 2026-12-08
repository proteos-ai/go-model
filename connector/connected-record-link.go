package connectormodel

import (
	"time"
)

// ConnectedRecordLink pairs one object in a connected system with one record,
// for one connector mapping and connection. It is updated in place and holds
// no field values: the ids of both sides, and per side a digest of the mapped
// values and the modification stamp at the last sync. The remote entity and
// the entity are the mapping's, so the link does not repeat them. A link is
// deleted with its mapping, its connection or its pair.
type ConnectedRecordLink struct {
	Id                  string `json:"id"`
	OrgId               string `json:"org_id"`
	ConnectorMappingKey string `json:"connector_mapping_key"`
	ConnectionId        string `json:"connection_id"`
	// RemoteId is the object's id in the connected system; RecordId the
	// record's. RecordId is set from the start: a pending link holds the id
	// its record will be created with, so a retried create cannot duplicate.
	// RemoteId is empty on one kind of link only: a pending link whose remote
	// object is being created (outbound), until the create answers with its
	// id.
	RemoteId string `json:"remote_id"`
	RecordId string `json:"record_id"`
	// RemoteDigest and RecordDigest are 8-byte hashes (16 hex characters) of
	// all mapped values of each side, taken after the last sync. Equal to the
	// digest of an incoming event means that side has not changed. Empty on a
	// pending link and on a tombstone.
	RemoteDigest string `json:"remote_digest,omitempty"`
	RecordDigest string `json:"record_digest,omitempty"`
	// RemoteVersion and RecordVersion are the modification stamps of each
	// side at the last sync. An event older than its side's version is
	// dropped.
	RemoteVersion *time.Time `json:"remote_version,omitempty"`
	RecordVersion *time.Time `json:"record_version,omitempty"`
	// LastInboundAt and LastOutboundAt are when each direction last WROTE
	// its target. A sync that found nothing to write leaves them.
	LastInboundAt  *time.Time `json:"last_inbound_at,omitempty"`
	LastOutboundAt *time.Time `json:"last_outbound_at,omitempty"`
	// WriteCount and WindowStartedAt are the circuit breaker's window: how
	// many writes since WindowStartedAt went the opposite way of the write
	// before them. A pair that keeps writing back and forth is suspended.
	WriteCount      int        `json:"write_count"`
	WindowStartedAt *time.Time `json:"window_started_at,omitempty"`

	Status       ConnectedRecordLinkStatus `json:"status" sortable:""`
	StatusDetail string                    `json:"status_detail,omitempty"`
	CreatedAt    time.Time                 `json:"created_at" sortable:""`
	UpdatedAt    time.Time                 `json:"updated_at" sortable:""`
}

// ConnectedRecordLinkStatus is where a pair stands.
type ConnectedRecordLinkStatus string

const (
	// Pending: the link is saved and the target's create has not been
	// confirmed yet.
	ConnectedRecordLinkStatusPending ConnectedRecordLinkStatus = "pending"
	ConnectedRecordLinkStatusLinked  ConnectedRecordLinkStatus = "linked"
	// Tombstone: one side was deleted while deletes are ignored. The link
	// stays so the surviving side does not recreate the deleted object.
	ConnectedRecordLinkStatusTombstone ConnectedRecordLinkStatus = "tombstone"
	// Suspended: the circuit breaker stopped a pair that kept writing.
	ConnectedRecordLinkStatusSuspended ConnectedRecordLinkStatus = "suspended"
	ConnectedRecordLinkStatusError     ConnectedRecordLinkStatus = "error"
)

func (status ConnectedRecordLinkStatus) IsValid() bool {
	switch status {
	case ConnectedRecordLinkStatusPending, ConnectedRecordLinkStatusLinked, ConnectedRecordLinkStatusTombstone,
		ConnectedRecordLinkStatusSuspended, ConnectedRecordLinkStatusError:
		return true
	}
	return false
}
