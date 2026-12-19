ALTER TABLE managed_workspace_limits ADD COLUMN client_limit BIGINT CHECK (client_limit >= 0);
ALTER TABLE managed_workspace_limits ADD COLUMN retained_file_bytes_limit BIGINT CHECK (retained_file_bytes_limit >= 0);
SELECT 1;
