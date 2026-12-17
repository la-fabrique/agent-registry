-- Company tools: same shape as the registry's tagged kinds (namespace, name, tag), so its generic store serves them.
CREATE TABLE IF NOT EXISTS company_tools (
    namespace character varying(255) NOT NULL,
    name character varying(255) NOT NULL,
    tag character varying(255) NOT NULL,
    uid uuid DEFAULT gen_random_uuid() NOT NULL,
    generation bigint DEFAULT 1 NOT NULL,
    labels jsonb DEFAULT '{}'::jsonb NOT NULL,
    annotations jsonb DEFAULT '{}'::jsonb NOT NULL,
    spec jsonb NOT NULL,
    content_hash character(64) NOT NULL,
    status jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deletion_timestamp timestamp with time zone,
    PRIMARY KEY (namespace, name, tag)
);

CREATE INDEX IF NOT EXISTS company_tools_labels_gin
    ON company_tools USING gin (labels);

CREATE INDEX IF NOT EXISTS company_tools_list_alive
    ON company_tools USING btree (namespace, name, tag, updated_at)
    WHERE deletion_timestamp IS NULL;

CREATE INDEX IF NOT EXISTS company_tools_tags_alive
    ON company_tools USING btree (namespace, name, updated_at DESC, tag DESC)
    WHERE deletion_timestamp IS NULL;

CREATE INDEX IF NOT EXISTS company_tools_terminating
    ON company_tools USING btree (deletion_timestamp)
    WHERE deletion_timestamp IS NOT NULL;

CREATE OR REPLACE TRIGGER company_tools_set_updated_at
    BEFORE UPDATE ON company_tools
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
