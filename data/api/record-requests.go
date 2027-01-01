package dataapi

import (
	"encoding/json"
	"go.proteos.ai/model/common"
	"go.proteos.ai/model/data"
)

// CreateRecordRequest represents the request to create a new record
type CreateRecordRequest struct {
	Data map[string]any `json:"data" validate:"required"`
}

// UpdateRecordRequest represents the request to update an existing record
type UpdateRecordRequest struct {
	Data map[string]any `json:"data" validate:"required"`
}

// GetManyRecordsQuery represents the query parameters for listing records
type GetManyRecordsQuery struct {
	Query *common.ClientQuery `json:"query,omitempty"`
	common.Pagination
	common.Sorting
}

// GetManyRecordsResponse represents the response for listing records
type GetManyRecordsResponse struct {
	Meta common.ResponseMeta `json:"meta"`
	Data []datamodel.Record  `json:"data"`
}

// ClaimRecordsRequest is the body of POST /data/v1/records/{entitySlug}/claim:
// take records whose time has come, so that no other caller takes them too.
//
// A record is due when its Due attribute is not later than now, and free when
// its Lease attribute is empty or not later than now. Each record taken gets
// its lease set to now plus LeaseSeconds. A caller that finishes a record
// clears or moves the due time itself; one that dies leaves the lease to run
// out, after which the record is due again.
type ClaimRecordsRequest struct {
	// Due names the datetime attribute that says when a record is due.
	Due string `json:"due"`
	// Lease names the datetime attribute that holds the lease.
	Lease string `json:"lease"`
	// LeaseSeconds is how long a taken record stays taken, 1 to 3600.
	LeaseSeconds int `json:"lease_seconds"`
	// Limit is the most records to take, 1 to 100. Zero means 1.
	Limit int `json:"limit,omitempty"`
	// Where narrows the claim to the records that match it, in the filter
	// shape record lists take as `_filter`. Nil takes any due record. Fields
	// are the entity's own attributes and columns; relation hops are refused.
	Where *common.FilterGroup `json:"where,omitempty"`
}

// ClaimRecordsResponse holds the records taken, earliest due first, as they
// are stored after the claim. It is empty when nothing was due and free.
type ClaimRecordsResponse struct {
	Data []datamodel.Record `json:"data"`
}

// === Batch Operations ===

// BatchTransactionStatus represents the status of a batch transaction
type BatchTransactionStatus string

const (
	BatchTransactionStatusSuccess BatchTransactionStatus = "success"
	BatchTransactionStatusError   BatchTransactionStatus = "error"
)

// BatchTransactionError represents an error in a batch transaction. Code,
// Status and Details are the SAME facts the single-record endpoint would have
// answered with (e.g. 409 record_duplicate + details), so a batch row's
// failure is as actionable as a standalone write's.
type BatchTransactionError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Status  int            `json:"status,omitempty"`
	Details map[string]any `json:"details,omitempty"`
}

// --- Batch Upsert ---

// BatchUpsertTransaction represents a single transaction in a batch upsert request
type BatchUpsertTransaction struct {
	TransactionId string          `json:"transaction_id"`
	Data          json.RawMessage `json:"data"`
}

// BatchUpsertTransactionResult represents the result of a single batch upsert transaction
type BatchUpsertTransactionResult struct {
	TransactionId string                 `json:"transaction_id"`
	Status        BatchTransactionStatus `json:"status"`
	Record        datamodel.Record       `json:"record,omitempty"`
	Error         *BatchTransactionError `json:"error,omitempty"`
}

// BatchUpsertRecordsResponse represents the response for a batch upsert operation
type BatchUpsertRecordsResponse struct {
	Results []BatchUpsertTransactionResult `json:"results"`
}

// --- Batch Create ---

// BatchCreateTransaction represents a single transaction in a batch create request
type BatchCreateTransaction struct {
	TransactionId string          `json:"transaction_id"`
	Data          json.RawMessage `json:"data"`
}

// BatchCreateTransactionResult represents the result of a single batch create transaction
type BatchCreateTransactionResult struct {
	TransactionId string                 `json:"transaction_id"`
	Status        BatchTransactionStatus `json:"status"`
	Record        datamodel.Record       `json:"record,omitempty"`
	Error         *BatchTransactionError `json:"error,omitempty"`
}

// BatchCreateRecordsResponse represents the response for a batch create operation
type BatchCreateRecordsResponse struct {
	Results []BatchCreateTransactionResult `json:"results"`
}

// --- Batch Update ---

// BatchUpdateTransaction represents a single transaction in a batch update request
type BatchUpdateTransaction struct {
	TransactionId string          `json:"transaction_id"`
	Id            string          `json:"id"`
	Data          json.RawMessage `json:"data"`
}

// BatchUpdateTransactionResult represents the result of a single batch update transaction
type BatchUpdateTransactionResult struct {
	TransactionId string                 `json:"transaction_id"`
	Status        BatchTransactionStatus `json:"status"`
	Record        datamodel.Record       `json:"record,omitempty"`
	Error         *BatchTransactionError `json:"error,omitempty"`
}

// BatchUpdateRecordsResponse represents the response for a batch update operation
type BatchUpdateRecordsResponse struct {
	Results []BatchUpdateTransactionResult `json:"results"`
}

// --- Batch Delete ---

// BatchDeleteTransaction represents a single transaction in a batch delete request
type BatchDeleteTransaction struct {
	TransactionId string `json:"transaction_id"`
	Id            string `json:"id"`
}

// BatchDeleteTransactionResult represents the result of a single batch delete transaction
type BatchDeleteTransactionResult struct {
	TransactionId string                 `json:"transaction_id"`
	Status        BatchTransactionStatus `json:"status"`
	Error         *BatchTransactionError `json:"error,omitempty"`
}

// BatchDeleteRecordsResponse represents the response for a batch delete operation
type BatchDeleteRecordsResponse struct {
	Results []BatchDeleteTransactionResult `json:"results"`
}
