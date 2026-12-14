-- BESCOM INITIAL FOUNDATION v0.1 | 2026-12-14 | PostgreSQL 17 target
-- DESIGN CANDIDATE. Empty database only; no DROP/ALTER existing schema, no production migration.
-- Source: datvtph41107/bescom @ a70cd25a36d6d966db8b0a504c75938c619136f7
-- Application owns current authorization, transactional mutation, cryptographic proofs, revision checking and rights.
-- FK Level includes optional dependencies. It is a DDL ordering metric, not a domain ranking.

BEGIN;


-- ========== L0 ==========

-- 01_Identity | Canonical verified account. Email ownership proof is enforced during formation, not by a stored verified flag.
CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY,
    name text,
    email text NOT NULL UNIQUE,
    password_hash text,
    google_user_id text UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_pkey PRIMARY KEY (id),
    CONSTRAINT users_email_normalized_check CHECK (email = lower(btrim(email)) AND email <> ''),
    CONSTRAINT users_credential_check CHECK (password_hash IS NOT NULL OR google_user_id IS NOT NULL),
    CONSTRAINT users_password_nonempty_check CHECK (password_hash IS NULL OR password_hash <> ''),
    CONSTRAINT users_google_nonempty_check CHECK (google_user_id IS NULL OR google_user_id <> ''),
    CONSTRAINT users_times_check CHECK (updated_at >= created_at)
);

-- 02_Language | Learning/content language catalog. UI locale remains independent.
CREATE TABLE languages (
    id bigint GENERATED ALWAYS AS IDENTITY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    CONSTRAINT languages_pkey PRIMARY KEY (id),
    CONSTRAINT languages_code_check CHECK (code <> '' AND code = lower(btrim(code))),
    CONSTRAINT languages_name_check CHECK (btrim(name) <> '')
);

-- 01_Identity | Pending password-first registration; consume atomically when creating a verified User. Not an account.
CREATE TABLE registrations (
    email text NOT NULL,
    password_hash text NOT NULL,
    browser_hash bytea NOT NULL,
    code_mac bytea NOT NULL,
    link_hash bytea NOT NULL UNIQUE,
    attempts integer NOT NULL DEFAULT 0,
    issued_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    retained_until timestamptz NOT NULL,
    CONSTRAINT registrations_pkey PRIMARY KEY (email),
    CONSTRAINT registrations_email_normalized_check CHECK (email = lower(btrim(email)) AND email <> ''),
    CONSTRAINT registrations_attempts_check CHECK (attempts >= 0),
    CONSTRAINT registrations_times_check CHECK (issued_at < expires_at AND expires_at <= retained_until)
);
CREATE INDEX registrations_retained_until_idx ON registrations (retained_until);

-- 03_Technical | Atomic rate-limit bucket. No dependency on User existence.
CREATE TABLE auth_rate_limits (
    bucket_hash bytea NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    window_ends_at timestamptz NOT NULL,
    CONSTRAINT auth_rate_limits_pkey PRIMARY KEY (bucket_hash),
    CONSTRAINT auth_rate_limits_attempts_check CHECK (attempts >= 0)
);
CREATE INDEX auth_rate_limits_window_ends_at_idx ON auth_rate_limits (window_ends_at);

-- 03_Technical | PROVISIONAL: bounded state/PKCE transaction. One-time consume; current OAuth lifecycle must be rechecked.
CREATE TABLE google_oauth_requests (
    state_hash bytea NOT NULL,
    browser_hash bytea NOT NULL,
    code_verifier text NOT NULL,
    intent text NOT NULL,
    session_hash bytea,
    stay_signed_in boolean NOT NULL DEFAULT false,
    expires_at timestamptz NOT NULL,
    CONSTRAINT google_oauth_requests_pkey PRIMARY KEY (state_hash),
    CONSTRAINT google_oauth_requests_intent_check CHECK (intent IN ('sign_in','link')),
    CONSTRAINT google_oauth_requests_session_scope_check CHECK ((intent = 'link' AND session_hash IS NOT NULL) OR (intent = 'sign_in' AND session_hash IS NULL))
);
CREATE INDEX google_oauth_requests_expires_at_idx ON google_oauth_requests (expires_at);

-- 03_Technical | PROVISIONAL: MAC of identity type and value; short-lived deletion race guard, not a permanent ban.
CREATE TABLE account_deletion_guards (
    identity_hash bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    CONSTRAINT account_deletion_guards_pkey PRIMARY KEY (identity_hash)
);
CREATE INDEX account_deletion_guards_expires_at_idx ON account_deletion_guards (expires_at);

-- 09_Composition | System catalog identity of a prepared experience. Catalog metadata is not runtime support or entitlement.
CREATE TABLE modules (
    id bigint GENERATED ALWAYS AS IDENTITY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    description text,
    CONSTRAINT modules_pkey PRIMARY KEY (id),
    CONSTRAINT modules_code_check CHECK (btrim(code) <> ''),
    CONSTRAINT modules_name_check CHECK (btrim(name) <> '')
);

-- 09_Composition | System catalog of independently useful practice capabilities. Actual implementation and compatibility live in code.
CREATE TABLE kits (
    id bigint GENERATED ALWAYS AS IDENTITY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    description text,
    CONSTRAINT kits_pkey PRIMARY KEY (id),
    CONSTRAINT kits_code_check CHECK (btrim(code) <> ''),
    CONSTRAINT kits_name_check CHECK (btrim(name) <> '')
);


-- ========== L1 ==========

-- 01_Identity | Current reset proof and explicit Google auto-link eligibility. No reset history.
CREATE TABLE user_security_settings (
    user_id bigint NOT NULL,
    password_reset_hash bytea UNIQUE,
    password_reset_issued_at timestamptz,
    password_reset_expires_at timestamptz,
    google_auto_link_allowed boolean NOT NULL DEFAULT false,
    CONSTRAINT user_security_settings_pkey PRIMARY KEY (user_id),
    CONSTRAINT user_security_settings_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT user_security_settings_reset_proof_check CHECK ((password_reset_hash IS NULL AND password_reset_issued_at IS NULL AND password_reset_expires_at IS NULL) OR (password_reset_hash IS NOT NULL AND password_reset_issued_at IS NOT NULL AND password_reset_expires_at IS NOT NULL AND password_reset_expires_at > password_reset_issued_at))
);

-- 01_Identity | One current session row per browser context; expiry checked on request. Revocation deletes row.
CREATE TABLE user_sessions (
    id bigint GENERATED ALWAYS AS IDENTITY,
    user_id bigint NOT NULL,
    token_hash bytea NOT NULL UNIQUE,
    browser_context_hash bytea NOT NULL UNIQUE,
    auth_method text NOT NULL,
    user_agent text,
    authenticated_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    idle_timeout_seconds integer NOT NULL,
    idle_expires_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    CONSTRAINT user_sessions_pkey PRIMARY KEY (id),
    CONSTRAINT user_sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT user_sessions_method_check CHECK (auth_method IN ('password','google')),
    CONSTRAINT user_sessions_idle_check CHECK (idle_timeout_seconds > 0),
    CONSTRAINT user_sessions_times_check CHECK (authenticated_at <= last_seen_at AND last_seen_at < idle_expires_at AND idle_expires_at <= expires_at)
);
CREATE INDEX user_sessions_user_id_idx ON user_sessions (user_id);
CREATE INDEX user_sessions_expires_at_idx ON user_sessions (expires_at);
CREATE INDEX user_sessions_idle_expires_at_idx ON user_sessions (idle_expires_at);

-- 01_Identity | Optional account-level localization and theme; NULL inherits product default.
CREATE TABLE user_settings (
    user_id bigint NOT NULL,
    locale text,
    theme text,
    CONSTRAINT user_settings_pkey PRIMARY KEY (user_id),
    CONSTRAINT user_settings_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT user_settings_theme_check CHECK (theme IS NULL OR theme IN ('light','dark','system'))
);

-- 04_Notification | User-addressed inbox, independent of invitation and login session. Payload is display context only, never authority.
CREATE TABLE notifications (
    id bigint GENERATED ALWAYS AS IDENTITY,
    user_id bigint NOT NULL,
    sender_user_id bigint,
    type text NOT NULL,
    data jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    read_at timestamptz,
    CONSTRAINT notifications_pkey PRIMARY KEY (id),
    CONSTRAINT notifications_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT notifications_sender_user_id_fkey FOREIGN KEY (sender_user_id) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT notifications_data_check CHECK (jsonb_typeof(data) = 'object'),
    CONSTRAINT notifications_read_check CHECK (read_at IS NULL OR read_at >= created_at)
);
CREATE INDEX notifications_user_id_created_at_id_idx ON notifications (user_id, created_at, id);
CREATE INDEX notifications_sender_user_id_idx ON notifications (sender_user_id);
CREATE INDEX notifications_unread_idx ON notifications (user_id, created_at, id) WHERE read_at IS NULL;

-- 05_Team | Collective identity with one governing owner. Names are labels, not identities.
CREATE TABLE teams (
    id bigint GENERATED ALWAYS AS IDENTITY,
    owner_user_id bigint NOT NULL,
    name text NOT NULL,
    description text,
    logo_color text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT teams_pkey PRIMARY KEY (id),
    CONSTRAINT teams_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT teams_name_check CHECK (char_length(btrim(name)) BETWEEN 1 AND 100),
    CONSTRAINT teams_times_check CHECK (updated_at >= created_at)
);
CREATE INDEX teams_owner_user_id_idx ON teams (owner_user_id);

-- 11_Evidence | Optional learner-language goal and self-reported level. No inferred mastery fields or cross-team aggregation.
CREATE TABLE learning_profiles (
    user_id bigint NOT NULL,
    language_id bigint NOT NULL,
    goal text,
    self_reported_level text,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT learning_profiles_pkey PRIMARY KEY (user_id, language_id),
    CONSTRAINT learning_profiles_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT learning_profiles_language_id_fkey FOREIGN KEY (language_id) REFERENCES languages (id) ON DELETE RESTRICT
);
CREATE INDEX learning_profiles_language_id_idx ON learning_profiles (language_id);


-- ========== L2 ==========

-- 05_Team | Current non-owner membership only. Owner is in teams; cross-table exclusion enforced by coordinated mutations.
CREATE TABLE team_members (
    team_id bigint NOT NULL,
    user_id bigint NOT NULL,
    role text NOT NULL DEFAULT 'member',
    joined_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT team_members_pkey PRIMARY KEY (team_id, user_id),
    CONSTRAINT team_members_team_id_fkey FOREIGN KEY (team_id) REFERENCES teams (id) ON DELETE RESTRICT,
    CONSTRAINT team_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT team_members_role_check CHECK (role IN ('admin','member'))
);
CREATE INDEX team_members_user_id_team_id_idx ON team_members (user_id, team_id);

-- 05_Team | Reusable invitation capability, not recipient list. Signed link plus optional keyed code; revoke by deletion.
CREATE TABLE team_invitations (
    id bigint GENERATED ALWAYS AS IDENTITY,
    team_id bigint NOT NULL,
    inviter_user_id bigint NOT NULL,
    code_mac bytea,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    CONSTRAINT team_invitations_pkey PRIMARY KEY (id),
    CONSTRAINT team_invitations_team_id_fkey FOREIGN KEY (team_id) REFERENCES teams (id) ON DELETE CASCADE,
    CONSTRAINT team_invitations_inviter_user_id_fkey FOREIGN KEY (inviter_user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT team_invitations_times_check CHECK (expires_at > created_at)
);
CREATE INDEX team_invitations_team_id_expires_at_idx ON team_invitations (team_id, expires_at);
CREATE INDEX team_invitations_inviter_user_id_idx ON team_invitations (inviter_user_id);
CREATE INDEX team_invitations_expires_at_idx ON team_invitations (expires_at);

-- 06_Workspace | Exactly one owner: User OR Team. Actual work requires this context. No workspace_members.
CREATE TABLE workspaces (
    id bigint GENERATED ALWAYS AS IDENTITY,
    owner_user_id bigint,
    owner_team_id bigint,
    target_language_id bigint,
    name text NOT NULL,
    description text,
    logo_color text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspaces_pkey PRIMARY KEY (id),
    CONSTRAINT workspaces_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT workspaces_owner_team_id_fkey FOREIGN KEY (owner_team_id) REFERENCES teams (id) ON DELETE RESTRICT,
    CONSTRAINT workspaces_target_language_id_fkey FOREIGN KEY (target_language_id) REFERENCES languages (id) ON DELETE RESTRICT,
    CONSTRAINT workspaces_exclusive_owner_check CHECK ((owner_user_id IS NOT NULL) <> (owner_team_id IS NOT NULL)),
    CONSTRAINT workspaces_name_check CHECK (char_length(btrim(name)) BETWEEN 1 AND 100),
    CONSTRAINT workspaces_times_check CHECK (updated_at >= created_at)
);
CREATE INDEX workspaces_owner_user_id_idx ON workspaces (owner_user_id);
CREATE INDEX workspaces_owner_team_id_idx ON workspaces (owner_team_id);
CREATE INDEX workspaces_target_language_id_idx ON workspaces (target_language_id);

-- 07_Resource | Reusable material identity; system, personal or team custody, independent of any workspace binding.
CREATE TABLE resources (
    id bigint GENERATED ALWAYS AS IDENTITY,
    owner_user_id bigint,
    owner_team_id bigint,
    created_by_user_id bigint,
    language_id bigint,
    owner_kind text NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    visibility text NOT NULL DEFAULT 'private',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT resources_pkey PRIMARY KEY (id),
    CONSTRAINT resources_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT resources_owner_team_id_fkey FOREIGN KEY (owner_team_id) REFERENCES teams (id) ON DELETE RESTRICT,
    CONSTRAINT resources_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT resources_language_id_fkey FOREIGN KEY (language_id) REFERENCES languages (id) ON DELETE RESTRICT,
    CONSTRAINT resources_owner_check CHECK ((owner_kind = 'system' AND owner_user_id IS NULL AND owner_team_id IS NULL) OR (owner_kind = 'user' AND owner_user_id IS NOT NULL AND owner_team_id IS NULL) OR (owner_kind = 'team' AND owner_user_id IS NULL AND owner_team_id IS NOT NULL)),
    CONSTRAINT resources_visibility_check CHECK (visibility IN ('private','public')),
    CONSTRAINT resources_title_check CHECK (btrim(title) <> ''),
    CONSTRAINT resources_kind_check CHECK (btrim(kind) <> ''),
    CONSTRAINT resources_times_check CHECK (updated_at >= created_at)
);
CREATE INDEX resources_owner_user_id_idx ON resources (owner_user_id);
CREATE INDEX resources_owner_team_id_idx ON resources (owner_team_id);
CREATE INDEX resources_language_id_kind_idx ON resources (language_id, kind);
CREATE INDEX resources_created_by_user_id_idx ON resources (created_by_user_id);

-- 09_Composition | Optional reusable configuration identity, with explicit System/User/Team custody.
CREATE TABLE packages (
    id bigint GENERATED ALWAYS AS IDENTITY,
    owner_user_id bigint,
    owner_team_id bigint,
    owner_kind text NOT NULL,
    name text NOT NULL,
    description text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT packages_pkey PRIMARY KEY (id),
    CONSTRAINT packages_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT packages_owner_team_id_fkey FOREIGN KEY (owner_team_id) REFERENCES teams (id) ON DELETE RESTRICT,
    CONSTRAINT packages_owner_check CHECK ((owner_kind = 'system' AND owner_user_id IS NULL AND owner_team_id IS NULL) OR (owner_kind = 'user' AND owner_user_id IS NOT NULL AND owner_team_id IS NULL) OR (owner_kind = 'team' AND owner_user_id IS NULL AND owner_team_id IS NOT NULL)),
    CONSTRAINT packages_name_check CHECK (btrim(name) <> ''),
    CONSTRAINT packages_times_check CHECK (updated_at >= created_at)
);
CREATE INDEX packages_owner_user_id_idx ON packages (owner_user_id);
CREATE INDEX packages_owner_team_id_idx ON packages (owner_team_id);


-- ========== L3 ==========

-- 07_Resource | Meaningful immutable edition of a Resource, not a revision for each keystroke. Source metadata is optional.
CREATE TABLE resource_versions (
    id bigint GENERATED ALWAYS AS IDENTITY,
    resource_id bigint NOT NULL,
    created_by_user_id bigint,
    version_number integer NOT NULL,
    source_title text,
    source_url text,
    source_identifier text,
    source_license text,
    origin text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT resource_versions_pkey PRIMARY KEY (id),
    CONSTRAINT resource_versions_resource_id_version_number_key UNIQUE (resource_id, version_number),
    CONSTRAINT resource_versions_resource_id_id_key UNIQUE (resource_id, id),
    CONSTRAINT resource_versions_resource_id_fkey FOREIGN KEY (resource_id) REFERENCES resources (id) ON DELETE RESTRICT,
    CONSTRAINT resource_versions_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT resource_versions_version_check CHECK (version_number > 0),
    CONSTRAINT resource_versions_origin_check CHECK (origin IN ('human','external','system','ai_assisted','ai_generated'))
);
CREATE INDEX resource_versions_created_by_user_id_idx ON resource_versions (created_by_user_id);

-- 07_Resource | Explicit current resource grant to one User or Team. Membership and workspace binding do not create this grant.
CREATE TABLE resource_grants (
    id bigint GENERATED ALWAYS AS IDENTITY,
    resource_id bigint NOT NULL,
    grantee_user_id bigint,
    grantee_team_id bigint,
    granted_by_user_id bigint NOT NULL,
    can_use boolean NOT NULL DEFAULT false,
    can_edit boolean NOT NULL DEFAULT false,
    can_share boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    CONSTRAINT resource_grants_pkey PRIMARY KEY (id),
    CONSTRAINT resource_grants_resource_id_grantee_user_id_key UNIQUE (resource_id, grantee_user_id),
    CONSTRAINT resource_grants_resource_id_grantee_team_id_key UNIQUE (resource_id, grantee_team_id),
    CONSTRAINT resource_grants_resource_id_fkey FOREIGN KEY (resource_id) REFERENCES resources (id) ON DELETE CASCADE,
    CONSTRAINT resource_grants_grantee_user_id_fkey FOREIGN KEY (grantee_user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT resource_grants_grantee_team_id_fkey FOREIGN KEY (grantee_team_id) REFERENCES teams (id) ON DELETE CASCADE,
    CONSTRAINT resource_grants_granted_by_user_id_fkey FOREIGN KEY (granted_by_user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT resource_grants_audience_check CHECK ((grantee_user_id IS NOT NULL) <> (grantee_team_id IS NOT NULL)),
    CONSTRAINT resource_grants_time_check CHECK (expires_at IS NULL OR expires_at > created_at)
);
CREATE INDEX resource_grants_grantee_user_id_idx ON resource_grants (grantee_user_id);
CREATE INDEX resource_grants_grantee_team_id_idx ON resource_grants (grantee_team_id);
CREATE INDEX resource_grants_granted_by_user_id_idx ON resource_grants (granted_by_user_id);

-- 06_Workspace | Optional workspace grouping; no permission or content ownership inferred.
CREATE TABLE workspace_collections (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspace_collections_pkey PRIMARY KEY (id),
    CONSTRAINT workspace_collections_workspace_id_id_key UNIQUE (workspace_id, id),
    CONSTRAINT workspace_collections_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE,
    CONSTRAINT workspace_collections_name_check CHECK (btrim(name) <> '')
);

-- 09_Composition | Curated material discoverable from a prepared Module. Direct resource use remains valid.
CREATE TABLE module_resources (
    module_id bigint NOT NULL,
    resource_id bigint NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    CONSTRAINT module_resources_pkey PRIMARY KEY (module_id, resource_id),
    CONSTRAINT module_resources_module_id_fkey FOREIGN KEY (module_id) REFERENCES modules (id) ON DELETE CASCADE,
    CONSTRAINT module_resources_resource_id_fkey FOREIGN KEY (resource_id) REFERENCES resources (id) ON DELETE CASCADE,
    CONSTRAINT module_resources_order_check CHECK (sort_order >= 0)
);
CREATE INDEX module_resources_resource_id_idx ON module_resources (resource_id);

-- 09_Composition | Immutable meaningful package configuration release, without credentials or learning history.
CREATE TABLE package_versions (
    id bigint GENERATED ALWAYS AS IDENTITY,
    package_id bigint NOT NULL,
    created_by_user_id bigint,
    version_number integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT package_versions_pkey PRIMARY KEY (id),
    CONSTRAINT package_versions_package_id_version_number_key UNIQUE (package_id, version_number),
    CONSTRAINT package_versions_package_id_fkey FOREIGN KEY (package_id) REFERENCES packages (id) ON DELETE RESTRICT,
    CONSTRAINT package_versions_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT package_versions_version_check CHECK (version_number > 0)
);
CREATE INDEX package_versions_created_by_user_id_idx ON package_versions (created_by_user_id);

-- 10_Learning | Intended work or learning roadmap, scoped to Workspace; not actual time or competence.
CREATE TABLE learning_plans (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    created_by_user_id bigint NOT NULL,
    name text NOT NULL,
    goal text,
    start_date date,
    end_date date,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT learning_plans_pkey PRIMARY KEY (id),
    CONSTRAINT learning_plans_workspace_id_id_key UNIQUE (workspace_id, id),
    CONSTRAINT learning_plans_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE RESTRICT,
    CONSTRAINT learning_plans_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT learning_plans_name_check CHECK (btrim(name) <> ''),
    CONSTRAINT learning_plans_dates_check CHECK (start_date IS NULL OR end_date IS NULL OR end_date >= start_date),
    CONSTRAINT learning_plans_times_check CHECK (updated_at >= created_at)
);
CREATE INDEX learning_plans_created_by_user_id_idx ON learning_plans (created_by_user_id);


-- ========== L4 ==========

-- 07_Resource | A version-specific payload or locator; PDF/audio/text/transcript may be separate representations. No forced extraction.
CREATE TABLE resource_representations (
    id bigint GENERATED ALWAYS AS IDENTITY,
    resource_version_id bigint NOT NULL,
    language_id bigint,
    kind text NOT NULL,
    media_type text,
    content_text text,
    content_json jsonb,
    storage_key text,
    locator text,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT resource_representations_pkey PRIMARY KEY (id),
    CONSTRAINT resource_representations_resource_version_id_fkey FOREIGN KEY (resource_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT resource_representations_language_id_fkey FOREIGN KEY (language_id) REFERENCES languages (id) ON DELETE RESTRICT,
    CONSTRAINT resource_representations_payload_check CHECK ((kind = 'text' AND content_text IS NOT NULL AND content_json IS NULL AND storage_key IS NULL AND locator IS NULL) OR (kind = 'structured' AND content_text IS NULL AND content_json IS NOT NULL AND storage_key IS NULL AND locator IS NULL) OR (kind = 'file' AND content_text IS NULL AND content_json IS NULL AND storage_key IS NOT NULL AND locator IS NULL) OR (kind IN ('external','physical') AND content_text IS NULL AND content_json IS NULL AND storage_key IS NULL AND locator IS NOT NULL)),
    CONSTRAINT resource_representations_json_check CHECK (content_json IS NULL OR jsonb_typeof(content_json) = 'object')
);
CREATE INDEX resource_representations_resource_version_id_idx ON resource_representations (resource_version_id);
CREATE INDEX resource_representations_language_id_idx ON resource_representations (language_id);

-- 07_Resource | Lineage between versions for explicit copy, extraction, translation or other derivation. Not automatic sync.
CREATE TABLE resource_derivations (
    resource_version_id bigint NOT NULL,
    source_version_id bigint NOT NULL,
    kind text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT resource_derivations_pkey PRIMARY KEY (resource_version_id, source_version_id),
    CONSTRAINT resource_derivations_resource_version_id_fkey FOREIGN KEY (resource_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT resource_derivations_source_version_id_fkey FOREIGN KEY (source_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT resource_derivations_distinct_check CHECK (resource_version_id <> source_version_id),
    CONSTRAINT resource_derivations_kind_check CHECK (kind IN ('copy','extract','translate','derive'))
);
CREATE INDEX resource_derivations_source_version_id_idx ON resource_derivations (source_version_id);

-- 06_Workspace | Selected material in working scope; optional pinned version. Binding is not ownership or authorization.
CREATE TABLE workspace_resources (
    workspace_id bigint NOT NULL,
    resource_id bigint NOT NULL,
    resource_version_id bigint,
    added_by_user_id bigint NOT NULL,
    added_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspace_resources_pkey PRIMARY KEY (workspace_id, resource_id),
    CONSTRAINT workspace_resources_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE RESTRICT,
    CONSTRAINT workspace_resources_resource_id_fkey FOREIGN KEY (resource_id) REFERENCES resources (id) ON DELETE RESTRICT,
    CONSTRAINT workspace_resources_resource_id_resource_version_id_fkey FOREIGN KEY (resource_id, resource_version_id) REFERENCES resource_versions (resource_id, id) ON DELETE RESTRICT,
    CONSTRAINT workspace_resources_added_by_user_id_fkey FOREIGN KEY (added_by_user_id) REFERENCES users (id) ON DELETE RESTRICT
);
CREATE INDEX workspace_resources_resource_id_idx ON workspace_resources (resource_id);
CREATE INDEX workspace_resources_resource_version_id_idx ON workspace_resources (resource_version_id);
CREATE INDEX workspace_resources_added_by_user_id_idx ON workspace_resources (added_by_user_id);

-- 09_Composition | Pinned eligible material references in a reusable Package version; no ownership or grant transfer.
CREATE TABLE package_resources (
    package_version_id bigint NOT NULL,
    resource_version_id bigint NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    CONSTRAINT package_resources_pkey PRIMARY KEY (package_version_id, resource_version_id),
    CONSTRAINT package_resources_package_version_id_fkey FOREIGN KEY (package_version_id) REFERENCES package_versions (id) ON DELETE RESTRICT,
    CONSTRAINT package_resources_resource_version_id_fkey FOREIGN KEY (resource_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT package_resources_order_check CHECK (sort_order >= 0)
);
CREATE INDEX package_resources_resource_version_id_idx ON package_resources (resource_version_id);

-- 09_Composition | Kit instance/configuration in a Package version; JSON validated against code contract version.
CREATE TABLE package_kits (
    id bigint GENERATED ALWAYS AS IDENTITY,
    package_version_id bigint NOT NULL,
    kit_id bigint NOT NULL,
    contract_version integer NOT NULL,
    configuration jsonb NOT NULL DEFAULT '{}'::jsonb,
    sort_order integer NOT NULL DEFAULT 0,
    CONSTRAINT package_kits_pkey PRIMARY KEY (id),
    CONSTRAINT package_kits_kit_id_id_key UNIQUE (kit_id, id),
    CONSTRAINT package_kits_package_version_id_fkey FOREIGN KEY (package_version_id) REFERENCES package_versions (id) ON DELETE RESTRICT,
    CONSTRAINT package_kits_kit_id_fkey FOREIGN KEY (kit_id) REFERENCES kits (id) ON DELETE RESTRICT,
    CONSTRAINT package_kits_contract_check CHECK (contract_version > 0),
    CONSTRAINT package_kits_configuration_check CHECK (jsonb_typeof(configuration) = 'object'),
    CONSTRAINT package_kits_order_check CHECK (sort_order >= 0)
);
CREATE INDEX package_kits_package_version_id_sort_order_idx ON package_kits (package_version_id, sort_order);
CREATE INDEX package_kits_kit_id_idx ON package_kits (kit_id);

-- 09_Composition | Ordered units of a curriculum Resource version. Optional reusable material, not assignment or attempt.
CREATE TABLE curriculum_units (
    id bigint GENERATED ALWAYS AS IDENTITY,
    curriculum_version_id bigint NOT NULL,
    material_version_id bigint,
    position integer NOT NULL,
    title text NOT NULL,
    objectives text,
    CONSTRAINT curriculum_units_pkey PRIMARY KEY (id),
    CONSTRAINT curriculum_units_curriculum_version_id_position_key UNIQUE (curriculum_version_id, position),
    CONSTRAINT curriculum_units_curriculum_version_id_fkey FOREIGN KEY (curriculum_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT curriculum_units_material_version_id_fkey FOREIGN KEY (material_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT curriculum_units_position_check CHECK (position > 0),
    CONSTRAINT curriculum_units_title_check CHECK (btrim(title) <> ''),
    CONSTRAINT curriculum_units_material_check CHECK (material_version_id IS NULL OR material_version_id <> curriculum_version_id)
);
CREATE INDEX curriculum_units_material_version_id_idx ON curriculum_units (material_version_id);

-- 10_Learning | Planned task, optionally referencing a fixed reusable material. Execution is separate.
CREATE TABLE learning_plan_items (
    id bigint GENERATED ALWAYS AS IDENTITY,
    plan_id bigint NOT NULL,
    resource_version_id bigint,
    position integer NOT NULL,
    title text NOT NULL,
    scheduled_for date,
    planned_seconds integer,
    CONSTRAINT learning_plan_items_pkey PRIMARY KEY (id),
    CONSTRAINT learning_plan_items_plan_id_position_key UNIQUE (plan_id, position),
    CONSTRAINT learning_plan_items_plan_id_fkey FOREIGN KEY (plan_id) REFERENCES learning_plans (id) ON DELETE RESTRICT,
    CONSTRAINT learning_plan_items_resource_version_id_fkey FOREIGN KEY (resource_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT learning_plan_items_position_check CHECK (position > 0),
    CONSTRAINT learning_plan_items_duration_check CHECK (planned_seconds IS NULL OR planned_seconds > 0),
    CONSTRAINT learning_plan_items_title_check CHECK (btrim(title) <> '')
);
CREATE INDEX learning_plan_items_resource_version_id_idx ON learning_plan_items (resource_version_id);

-- 10_Learning | A scoped task distributed in Workspace; fixed material revision, distinct from reusable definition and actual work.
CREATE TABLE assignments (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    created_by_user_id bigint NOT NULL,
    resource_version_id bigint,
    title text NOT NULL,
    instructions text,
    audience text NOT NULL,
    opens_at timestamptz,
    due_at timestamptz,
    closes_at timestamptz,
    published_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT assignments_pkey PRIMARY KEY (id),
    CONSTRAINT assignments_workspace_id_id_key UNIQUE (workspace_id, id),
    CONSTRAINT assignments_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE RESTRICT,
    CONSTRAINT assignments_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT assignments_resource_version_id_fkey FOREIGN KEY (resource_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT assignments_audience_check CHECK (audience IN ('workspace','selected')),
    CONSTRAINT assignments_title_check CHECK (btrim(title) <> ''),
    CONSTRAINT assignments_open_due_check CHECK (opens_at IS NULL OR due_at IS NULL OR due_at >= opens_at),
    CONSTRAINT assignments_open_close_check CHECK (opens_at IS NULL OR closes_at IS NULL OR closes_at > opens_at),
    CONSTRAINT assignments_due_close_check CHECK (due_at IS NULL OR closes_at IS NULL OR closes_at >= due_at)
);
CREATE INDEX assignments_created_by_user_id_idx ON assignments (created_by_user_id);
CREATE INDEX assignments_resource_version_id_idx ON assignments (resource_version_id);


-- ========== L5 ==========

-- 07_Resource | Saved source anchor scoped to one representation; progressive precision, not pre-split content.
CREATE TABLE resource_segments (
    id bigint GENERATED ALWAYS AS IDENTITY,
    representation_id bigint NOT NULL,
    selector_type text NOT NULL,
    selector jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT resource_segments_pkey PRIMARY KEY (id),
    CONSTRAINT resource_segments_representation_id_fkey FOREIGN KEY (representation_id) REFERENCES resource_representations (id) ON DELETE RESTRICT,
    CONSTRAINT resource_segments_selector_type_check CHECK (selector_type IN ('page','text_quote','text_position','time_range','section','region')),
    CONSTRAINT resource_segments_selector_check CHECK (jsonb_typeof(selector) = 'object')
);
CREATE INDEX resource_segments_representation_id_idx ON resource_segments (representation_id);

-- 06_Workspace | Grouping of existing bindings; removal only removes association.
CREATE TABLE workspace_collection_resources (
    workspace_id bigint NOT NULL,
    collection_id bigint NOT NULL,
    resource_id bigint NOT NULL,
    added_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspace_collection_resources_pkey PRIMARY KEY (collection_id, resource_id),
    CONSTRAINT workspace_collection_resources_workspace_id_collection_id_fkey FOREIGN KEY (workspace_id, collection_id) REFERENCES workspace_collections (workspace_id, id) ON DELETE CASCADE,
    CONSTRAINT workspace_collection_resources_workspace_id_resource_id_fkey FOREIGN KEY (workspace_id, resource_id) REFERENCES workspace_resources (workspace_id, resource_id) ON DELETE CASCADE
);
CREATE INDEX workspace_collection_resources_workspace_id_resource_id_idx ON workspace_collection_resources (workspace_id, resource_id);

-- 06_Workspace | Per-person resume cursor for a specific representation; independent from notes and evidence.
CREATE TABLE workspace_resource_positions (
    workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    representation_id bigint NOT NULL,
    position jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspace_resource_positions_pkey PRIMARY KEY (workspace_id, user_id, representation_id),
    CONSTRAINT workspace_resource_positions_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE,
    CONSTRAINT workspace_resource_positions_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT workspace_resource_positions_representation_id_fkey FOREIGN KEY (representation_id) REFERENCES resource_representations (id) ON DELETE CASCADE,
    CONSTRAINT workspace_resource_positions_position_check CHECK (jsonb_typeof(position) = 'object')
);
CREATE INDEX workspace_resource_positions_user_id_idx ON workspace_resource_positions (user_id);
CREATE INDEX workspace_resource_positions_representation_id_idx ON workspace_resource_positions (representation_id);

-- 09_Composition | Actual optional practice configuration. Applying a package copies eligible configuration, not history or live linkage.
CREATE TABLE workspace_kits (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    kit_id bigint NOT NULL,
    source_package_kit_id bigint,
    contract_version integer NOT NULL,
    configuration jsonb NOT NULL DEFAULT '{}'::jsonb,
    revision integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspace_kits_pkey PRIMARY KEY (id),
    CONSTRAINT workspace_kits_workspace_id_id_key UNIQUE (workspace_id, id),
    CONSTRAINT workspace_kits_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE,
    CONSTRAINT workspace_kits_kit_id_fkey FOREIGN KEY (kit_id) REFERENCES kits (id) ON DELETE RESTRICT,
    CONSTRAINT workspace_kits_kit_id_source_package_kit_id_fkey FOREIGN KEY (kit_id, source_package_kit_id) REFERENCES package_kits (kit_id, id) ON DELETE RESTRICT,
    CONSTRAINT workspace_kits_contract_check CHECK (contract_version > 0),
    CONSTRAINT workspace_kits_configuration_check CHECK (jsonb_typeof(configuration) = 'object'),
    CONSTRAINT workspace_kits_revision_check CHECK (revision > 0),
    CONSTRAINT workspace_kits_times_check CHECK (updated_at >= created_at)
);
CREATE INDEX workspace_kits_workspace_id_kit_id_idx ON workspace_kits (workspace_id, kit_id);
CREATE INDEX workspace_kits_kit_id_idx ON workspace_kits (kit_id);
CREATE INDEX workspace_kits_source_package_kit_id_idx ON workspace_kits (source_package_kit_id);

-- 10_Learning | Selected intended recipients. Does not create Team membership or workspace authority.
CREATE TABLE assignment_members (
    assignment_id bigint NOT NULL,
    user_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT assignment_members_pkey PRIMARY KEY (assignment_id, user_id),
    CONSTRAINT assignment_members_assignment_id_fkey FOREIGN KEY (assignment_id) REFERENCES assignments (id) ON DELETE CASCADE,
    CONSTRAINT assignment_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT
);
CREATE INDEX assignment_members_user_id_idx ON assignment_members (user_id);


-- ========== L6 ==========

-- 08_Knowledge | Saved highlight/bookmark of a source segment. Private by default, not knowledge or proficiency.
CREATE TABLE workspace_annotations (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    resource_segment_id bigint NOT NULL,
    kind text NOT NULL,
    visibility text NOT NULL DEFAULT 'private',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspace_annotations_pkey PRIMARY KEY (id),
    CONSTRAINT workspace_annotations_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE RESTRICT,
    CONSTRAINT workspace_annotations_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT workspace_annotations_resource_segment_id_fkey FOREIGN KEY (resource_segment_id) REFERENCES resource_segments (id) ON DELETE RESTRICT,
    CONSTRAINT workspace_annotations_kind_check CHECK (kind IN ('highlight','bookmark')),
    CONSTRAINT workspace_annotations_visibility_check CHECK (visibility IN ('private','workspace'))
);
CREATE INDEX workspace_annotations_workspace_id_user_id_idx ON workspace_annotations (workspace_id, user_id);
CREATE INDEX workspace_annotations_resource_segment_id_idx ON workspace_annotations (resource_segment_id);
CREATE INDEX workspace_annotations_user_id_idx ON workspace_annotations (user_id);

-- 08_Knowledge | User-authored note, grammar explanation or error log. Optional anchor. Not cascade-deleted when resource is detached.
CREATE TABLE workspace_notes (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    resource_segment_id bigint,
    body text NOT NULL,
    visibility text NOT NULL DEFAULT 'private',
    revision integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspace_notes_pkey PRIMARY KEY (id),
    CONSTRAINT workspace_notes_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE RESTRICT,
    CONSTRAINT workspace_notes_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT workspace_notes_resource_segment_id_fkey FOREIGN KEY (resource_segment_id) REFERENCES resource_segments (id) ON DELETE RESTRICT,
    CONSTRAINT workspace_notes_body_check CHECK (btrim(body) <> ''),
    CONSTRAINT workspace_notes_visibility_check CHECK (visibility IN ('private','workspace')),
    CONSTRAINT workspace_notes_revision_check CHECK (revision > 0),
    CONSTRAINT workspace_notes_times_check CHECK (updated_at >= created_at)
);
CREATE INDEX workspace_notes_workspace_id_user_id_idx ON workspace_notes (workspace_id, user_id);
CREATE INDEX workspace_notes_resource_segment_id_idx ON workspace_notes (resource_segment_id);
CREATE INDEX workspace_notes_user_id_idx ON workspace_notes (user_id);

-- 08_Knowledge | Selected expression and its contextual meaning; personal by default. No global dictionary or automatic spelling deduplication.
CREATE TABLE vocabulary_items (
    id bigint GENERATED ALWAYS AS IDENTITY,
    origin_workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    language_id bigint NOT NULL,
    meaning_language_id bigint,
    resource_segment_id bigint,
    expression text NOT NULL,
    meaning text NOT NULL,
    example text,
    visibility text NOT NULL DEFAULT 'private',
    revision integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT vocabulary_items_pkey PRIMARY KEY (id),
    CONSTRAINT vocabulary_items_origin_workspace_id_fkey FOREIGN KEY (origin_workspace_id) REFERENCES workspaces (id) ON DELETE RESTRICT,
    CONSTRAINT vocabulary_items_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT vocabulary_items_language_id_fkey FOREIGN KEY (language_id) REFERENCES languages (id) ON DELETE RESTRICT,
    CONSTRAINT vocabulary_items_meaning_language_id_fkey FOREIGN KEY (meaning_language_id) REFERENCES languages (id) ON DELETE RESTRICT,
    CONSTRAINT vocabulary_items_resource_segment_id_fkey FOREIGN KEY (resource_segment_id) REFERENCES resource_segments (id) ON DELETE RESTRICT,
    CONSTRAINT vocabulary_items_content_check CHECK (btrim(expression) <> '' AND btrim(meaning) <> ''),
    CONSTRAINT vocabulary_items_visibility_check CHECK (visibility IN ('private','workspace')),
    CONSTRAINT vocabulary_items_revision_check CHECK (revision > 0),
    CONSTRAINT vocabulary_items_times_check CHECK (updated_at >= created_at)
);
CREATE INDEX vocabulary_items_origin_workspace_id_user_id_idx ON vocabulary_items (origin_workspace_id, user_id);
CREATE INDEX vocabulary_items_user_id_language_id_idx ON vocabulary_items (user_id, language_id);
CREATE INDEX vocabulary_items_meaning_language_id_idx ON vocabulary_items (meaning_language_id);
CREATE INDEX vocabulary_items_resource_segment_id_idx ON vocabulary_items (resource_segment_id);

-- 10_Learning | Actual user work in an eligible Workspace, not a mandatory timer, authentication session or learning outcome.
CREATE TABLE activities (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    language_id bigint,
    resource_version_id bigint,
    assignment_id bigint,
    learning_plan_item_id bigint,
    workspace_kit_id bigint,
    kit_contract_version integer,
    kit_configuration jsonb,
    kind text NOT NULL,
    started_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz,
    CONSTRAINT activities_pkey PRIMARY KEY (id),
    CONSTRAINT activities_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE RESTRICT,
    CONSTRAINT activities_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT activities_language_id_fkey FOREIGN KEY (language_id) REFERENCES languages (id) ON DELETE RESTRICT,
    CONSTRAINT activities_resource_version_id_fkey FOREIGN KEY (resource_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT activities_workspace_id_assignment_id_fkey FOREIGN KEY (workspace_id, assignment_id) REFERENCES assignments (workspace_id, id) ON DELETE RESTRICT,
    CONSTRAINT activities_learning_plan_item_id_fkey FOREIGN KEY (learning_plan_item_id) REFERENCES learning_plan_items (id) ON DELETE RESTRICT,
    CONSTRAINT activities_workspace_id_workspace_kit_id_fkey FOREIGN KEY (workspace_id, workspace_kit_id) REFERENCES workspace_kits (workspace_id, id) ON DELETE RESTRICT,
    CONSTRAINT activities_kind_check CHECK (btrim(kind) <> ''),
    CONSTRAINT activities_kit_snapshot_check CHECK ((workspace_kit_id IS NULL AND kit_contract_version IS NULL AND kit_configuration IS NULL) OR (workspace_kit_id IS NOT NULL AND kit_contract_version IS NOT NULL AND kit_contract_version > 0 AND kit_configuration IS NOT NULL AND jsonb_typeof(kit_configuration) = 'object')),
    CONSTRAINT activities_times_check CHECK (ended_at IS NULL OR ended_at >= started_at)
);
CREATE INDEX activities_workspace_id_user_id_started_at_idx ON activities (workspace_id, user_id, started_at);
CREATE INDEX activities_user_id_started_at_idx ON activities (user_id, started_at);
CREATE INDEX activities_language_id_idx ON activities (language_id);
CREATE INDEX activities_resource_version_id_idx ON activities (resource_version_id);
CREATE INDEX activities_assignment_id_idx ON activities (assignment_id);
CREATE INDEX activities_learning_plan_item_id_idx ON activities (learning_plan_item_id);
CREATE INDEX activities_workspace_kit_id_idx ON activities (workspace_kit_id);


-- ========== L7 ==========

-- 08_Knowledge | Explicit cross-workspace reference to eligible vocabulary. No permission, copy or learning history implied.
CREATE TABLE workspace_vocabulary_items (
    workspace_id bigint NOT NULL,
    vocabulary_item_id bigint NOT NULL,
    added_by_user_id bigint NOT NULL,
    added_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT workspace_vocabulary_items_pkey PRIMARY KEY (workspace_id, vocabulary_item_id),
    CONSTRAINT workspace_vocabulary_items_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE,
    CONSTRAINT workspace_vocabulary_items_vocabulary_item_id_fkey FOREIGN KEY (vocabulary_item_id) REFERENCES vocabulary_items (id) ON DELETE CASCADE,
    CONSTRAINT workspace_vocabulary_items_added_by_user_id_fkey FOREIGN KEY (added_by_user_id) REFERENCES users (id) ON DELETE RESTRICT
);
CREATE INDEX workspace_vocabulary_items_vocabulary_item_id_idx ON workspace_vocabulary_items (vocabulary_item_id);
CREATE INDEX workspace_vocabulary_items_added_by_user_id_idx ON workspace_vocabulary_items (added_by_user_id);

-- 10_Learning | Recorded observed or manual intervals. No automatic summation or focus/competence inference.
CREATE TABLE activity_intervals (
    id bigint GENERATED ALWAYS AS IDENTITY,
    activity_id bigint NOT NULL,
    kind text NOT NULL,
    origin text NOT NULL,
    started_at timestamptz NOT NULL,
    ended_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT activity_intervals_pkey PRIMARY KEY (id),
    CONSTRAINT activity_intervals_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES activities (id) ON DELETE RESTRICT,
    CONSTRAINT activity_intervals_kind_check CHECK (kind IN ('work','break','idle','unknown')),
    CONSTRAINT activity_intervals_origin_check CHECK (origin IN ('observed','manual')),
    CONSTRAINT activity_intervals_times_check CHECK (ended_at > started_at)
);
CREATE INDEX activity_intervals_activity_id_started_at_idx ON activity_intervals (activity_id, started_at);

-- 10_Learning | Actual response to a practice or task, bound to activity and original conditions. Not mastery.
CREATE TABLE attempts (
    id bigint GENERATED ALWAYS AS IDENTITY,
    activity_id bigint NOT NULL,
    attempt_number integer NOT NULL,
    response jsonb,
    conditions jsonb,
    assistance text NOT NULL DEFAULT 'unknown',
    started_at timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    CONSTRAINT attempts_pkey PRIMARY KEY (id),
    CONSTRAINT attempts_activity_id_attempt_number_key UNIQUE (activity_id, attempt_number),
    CONSTRAINT attempts_activity_id_id_key UNIQUE (activity_id, id),
    CONSTRAINT attempts_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES activities (id) ON DELETE RESTRICT,
    CONSTRAINT attempts_number_check CHECK (attempt_number > 0),
    CONSTRAINT attempts_assistance_check CHECK (assistance IN ('unknown','self_reported_unaided','assisted')),
    CONSTRAINT attempts_response_check CHECK (response IS NULL OR jsonb_typeof(response) = 'object'),
    CONSTRAINT attempts_conditions_check CHECK (conditions IS NULL OR jsonb_typeof(conditions) = 'object'),
    CONSTRAINT attempts_times_check CHECK (completed_at IS NULL OR completed_at >= started_at)
);


-- ========== L8 ==========

-- 10_Learning | Actual generated output recorded by fixed material version (essay/audio/etc). Reuse does not change original attempt.
CREATE TABLE activity_artifacts (
    id bigint GENERATED ALWAYS AS IDENTITY,
    activity_id bigint NOT NULL,
    attempt_id bigint,
    resource_version_id bigint NOT NULL,
    kind text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT activity_artifacts_pkey PRIMARY KEY (id),
    CONSTRAINT activity_artifacts_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES activities (id) ON DELETE RESTRICT,
    CONSTRAINT activity_artifacts_activity_id_attempt_id_fkey FOREIGN KEY (activity_id, attempt_id) REFERENCES attempts (activity_id, id) ON DELETE RESTRICT,
    CONSTRAINT activity_artifacts_resource_version_id_fkey FOREIGN KEY (resource_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT activity_artifacts_kind_check CHECK (kind IN ('draft','output','reflection'))
);
CREATE INDEX activity_artifacts_activity_id_idx ON activity_artifacts (activity_id);
CREATE INDEX activity_artifacts_attempt_id_idx ON activity_artifacts (attempt_id);
CREATE INDEX activity_artifacts_resource_version_id_idx ON activity_artifacts (resource_version_id);

-- 10_Learning | Explicit submission of a completed attempt from an eligible assignment activity; content frozen by application.
CREATE TABLE submissions (
    id bigint GENERATED ALWAYS AS IDENTITY,
    attempt_id bigint NOT NULL UNIQUE,
    submitted_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT submissions_pkey PRIMARY KEY (id),
    CONSTRAINT submissions_attempt_id_fkey FOREIGN KEY (attempt_id) REFERENCES attempts (id) ON DELETE RESTRICT
);

-- 11_Evidence | Bounded judgment on an attempt, with explicit assessor/criterion and optional score. Not automatic certification.
CREATE TABLE assessments (
    id bigint GENERATED ALWAYS AS IDENTITY,
    attempt_id bigint NOT NULL,
    assessor_user_id bigint,
    rubric_version_id bigint,
    origin text NOT NULL,
    criterion text NOT NULL,
    score numeric,
    max_score numeric,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT assessments_pkey PRIMARY KEY (id),
    CONSTRAINT assessments_attempt_id_fkey FOREIGN KEY (attempt_id) REFERENCES attempts (id) ON DELETE RESTRICT,
    CONSTRAINT assessments_assessor_user_id_fkey FOREIGN KEY (assessor_user_id) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT assessments_rubric_version_id_fkey FOREIGN KEY (rubric_version_id) REFERENCES resource_versions (id) ON DELETE RESTRICT,
    CONSTRAINT assessments_origin_check CHECK (origin IN ('self','teacher','peer','system','ai')),
    CONSTRAINT assessments_criterion_check CHECK (btrim(criterion) <> ''),
    CONSTRAINT assessments_score_check CHECK ((score IS NULL AND max_score IS NULL) OR (score IS NOT NULL AND max_score IS NOT NULL AND max_score > 0 AND score >= 0 AND score <= max_score))
);
CREATE INDEX assessments_attempt_id_created_at_idx ON assessments (attempt_id, created_at);
CREATE INDEX assessments_assessor_user_id_idx ON assessments (assessor_user_id);
CREATE INDEX assessments_rubric_version_id_idx ON assessments (rubric_version_id);

-- 11_Evidence | Feedback on actual attempt, attributable to human or system/AI. Can be revisable, not proof by itself.
CREATE TABLE attempt_feedback (
    id bigint GENERATED ALWAYS AS IDENTITY,
    attempt_id bigint NOT NULL,
    author_user_id bigint,
    origin text NOT NULL,
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT attempt_feedback_pkey PRIMARY KEY (id),
    CONSTRAINT attempt_feedback_attempt_id_fkey FOREIGN KEY (attempt_id) REFERENCES attempts (id) ON DELETE RESTRICT,
    CONSTRAINT attempt_feedback_author_user_id_fkey FOREIGN KEY (author_user_id) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT attempt_feedback_origin_check CHECK (origin IN ('self','teacher','peer','system','ai')),
    CONSTRAINT attempt_feedback_body_check CHECK (btrim(body) <> '')
);
CREATE INDEX attempt_feedback_attempt_id_created_at_idx ON attempt_feedback (attempt_id, created_at);
CREATE INDEX attempt_feedback_author_user_id_idx ON attempt_feedback (author_user_id);

-- 11_Evidence | Explicit selection of eligible own attempts for a personal reflection/portfolio. Current rights rechecked.
CREATE TABLE profile_attempts (
    user_id bigint NOT NULL,
    language_id bigint NOT NULL,
    attempt_id bigint NOT NULL,
    added_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT profile_attempts_pkey PRIMARY KEY (user_id, language_id, attempt_id),
    CONSTRAINT profile_attempts_user_id_language_id_fkey FOREIGN KEY (user_id, language_id) REFERENCES learning_profiles (user_id, language_id) ON DELETE CASCADE,
    CONSTRAINT profile_attempts_attempt_id_fkey FOREIGN KEY (attempt_id) REFERENCES attempts (id) ON DELETE CASCADE
);
CREATE INDEX profile_attempts_attempt_id_idx ON profile_attempts (attempt_id);

COMMIT;

-- Optional initial catalog seed (run separately, after review):
-- INSERT INTO languages (code, name) VALUES ('en','English'), ('vi','Vietnamese');
-- Catalog entries do not declare runtime support; Application config does.
