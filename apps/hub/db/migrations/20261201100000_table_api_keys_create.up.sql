BEGIN;

-- A user scopes the table: a key belongs to one person, who alone lists and revokes it.
CREATE TABLE public.api_keys
(
    id           UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID        NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid,
    workspace_id UUID        NOT NULL,
    name         TEXT        NOT NULL,
    -- APIKEY-INV-001: The row holds the digest of the value, and never the value.
    digest       BYTEA       NOT NULL,
    last_four    TEXT        NOT NULL,
    expires_on   DATE,
    expires_at   TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT api_keys_name_check CHECK (char_length(name) BETWEEN 1 AND 100),
    CONSTRAINT api_keys_digest_check CHECK (octet_length(digest) = 32),
    CONSTRAINT api_keys_last_four_check CHECK (char_length(last_four) = 4),
    CONSTRAINT api_keys_digest_key UNIQUE (digest),
    CONSTRAINT api_keys_expiry_check CHECK ((expires_on IS NULL) = (expires_at IS NULL)),
    -- APIKEY-INV-002: The pair names one membership for the life of the key. The
    -- cascade deletes the key with the membership.
    CONSTRAINT api_keys_member_fkey FOREIGN KEY (workspace_id, user_id)
        REFERENCES public.workspace_members (workspace_id, user_id) ON DELETE CASCADE
);

CREATE INDEX api_keys_user_idx ON public.api_keys (user_id, id);

ALTER TABLE public.api_keys
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.api_keys
    FORCE ROW LEVEL SECURITY;

CREATE POLICY api_keys_user_isolation ON public.api_keys
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

-- A request names its key before its user. Only the holder of the value computes the
-- digest, so the read proves the possession.
CREATE POLICY api_keys_holder_read ON public.api_keys
    FOR SELECT
    USING (digest = decode(NULLIF(current_setting('app.api_key_digest', true), ''), 'hex'));

CREATE TRIGGER set_updated_at
    BEFORE UPDATE
    ON public.api_keys
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

COMMIT;
