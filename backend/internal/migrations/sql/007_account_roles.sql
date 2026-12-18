BEGIN;

-- Administrative privileges are provisioned out-of-band by trusted operators.
-- No public endpoint may grant or modify these roles.
CREATE TABLE account_roles (
    account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('platform_admin','merchant_reviewer','support')),
    granted_by uuid REFERENCES accounts(id),
    granted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, role)
);
CREATE INDEX account_roles_role_idx ON account_roles(role, account_id);

COMMIT;
