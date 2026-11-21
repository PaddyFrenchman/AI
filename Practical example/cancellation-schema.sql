-- Standalone teaching schema, NOT a migration to run against the banking repository.
-- Apply only to an empty disposable PostgreSQL database/schema.
BEGIN;
CREATE SCHEMA bank_cancel_lab;

CREATE TABLE bank_cancel_lab.actor_permission (
    tenant_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    can_cancel boolean NOT NULL DEFAULT false,
    PRIMARY KEY (tenant_id, actor_id)
);

CREATE TABLE bank_cancel_lab.transfer_request (
    transfer_id uuid PRIMARY KEY,
    tenant_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    status text NOT NULL CHECK (status IN
        ('Received', 'In process', 'Completed', 'Rejected', 'Cancelled')),
    decision text NOT NULL CHECK (decision IN
        ('Pending', 'Validated', 'Rejection pending')),
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE bank_cancel_lab.transfer_outbox (
    transfer_id uuid PRIMARY KEY REFERENCES bank_cancel_lab.transfer_request,
    processing_status text NOT NULL CHECK (processing_status IN
        ('Received', 'In process', 'Completed', 'Rejected', 'Cancelled'))
);

CREATE TABLE bank_cancel_lab.cancellation_operation (
    tenant_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    idempotency_key uuid NOT NULL,
    transfer_id uuid NOT NULL REFERENCES bank_cancel_lab.transfer_request,
    reason_code text NOT NULL CHECK (reason_code IN
        ('customer_request', 'operator_request')),
    payload_digest text NOT NULL,
    outcome text NOT NULL CHECK (outcome IN
        ('cancelled', 'too_late', 'already_rejected', 'already_cancelled', 'rejection_pending')),
    decision_status text NOT NULL,
    decision_version bigint NOT NULL,
    decided_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (tenant_id, actor_id, idempotency_key)
);

CREATE TABLE bank_cancel_lab.request_status_history (
    history_id uuid PRIMARY KEY,
    transfer_id uuid NOT NULL REFERENCES bank_cancel_lab.transfer_request,
    old_status text NOT NULL,
    new_status text NOT NULL,
    version bigint NOT NULL,
    cause_id uuid NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (transfer_id, version)
);

CREATE TABLE bank_cancel_lab.outbox_events (
    event_id uuid PRIMARY KEY,
    transfer_id uuid NOT NULL REFERENCES bank_cancel_lab.transfer_request,
    event_type text NOT NULL,
    aggregate_version bigint NOT NULL,
    payload jsonb NOT NULL,
    publication_status text NOT NULL DEFAULT 'Pending'
        CHECK (publication_status IN ('Pending', 'Published')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    claim_token uuid,
    claim_until timestamptz,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    published_at timestamptz
);
CREATE UNIQUE INDEX one_cancelled_event_per_transfer
    ON bank_cancel_lab.outbox_events (transfer_id)
    WHERE event_type = 'TransferCancelled';

CREATE TABLE bank_cancel_lab.consumer_inbox (
    consumer_name text NOT NULL,
    event_id uuid NOT NULL,
    payload_digest text NOT NULL,
    handled_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (consumer_name, event_id)
);

-- This receipt models evidence of posting; account balances and balanced journal
-- entries are deliberately outside this minimal schema. Real integration MUST
-- use the bank's atomic ledger transaction and accounting invariants.
CREATE TABLE bank_cancel_lab.journal_transactions (
    transfer_id uuid PRIMARY KEY REFERENCES bank_cancel_lab.transfer_request,
    journal_id uuid NOT NULL UNIQUE,
    posted_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
COMMIT;
