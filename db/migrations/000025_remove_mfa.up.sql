-- Retire optional two-factor authentication in the development schema.
-- Stop old application processes before running this migration.
BEGIN;
LOCK TABLE user_totp_credentials IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM user_totp_credentials) THEN
        RAISE EXCEPTION 'Active two-factor credentials exist. Disable them using the previous application before migrating.';
    END IF;
END $$;
DROP TABLE mfa_login_proofs;
DROP TABLE mfa_verification_budgets;
DROP TABLE totp_recovery_codes;
DROP TABLE pending_totp_enrollments;
DROP TABLE user_totp_credentials;
ALTER TABLE sessions DROP COLUMN second_factor;
COMMIT;
