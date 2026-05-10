CREATE TABLE sessions (
    id UUID PRIMARY KEY,
    request_id TEXT NOT NULL UNIQUE,
    user_id UUID NOT NULL,
    course_id UUID NOT NULL,
    resource_id UUID,
    launch_type TEXT NOT NULL,
    status TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX sessions_user_course_idx ON sessions (user_id, course_id);
CREATE INDEX sessions_active_updated_idx ON sessions (updated_at) WHERE status = 'ACTIVE';

CREATE TABLE outbox (
    id BIGSERIAL PRIMARY KEY,
    aggregate_id UUID NOT NULL,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    published_at TIMESTAMPTZ
);

CREATE INDEX outbox_pending_idx ON outbox (id) WHERE published_at IS NULL;
