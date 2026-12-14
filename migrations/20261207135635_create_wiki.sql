-- +goose Up
CREATE TABLE wiki_sections (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  parent_id UUID REFERENCES wiki_sections(id),
  title VARCHAR(200) NOT NULL,
  sort_order INT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at TIMESTAMPTZ
);
CREATE INDEX wiki_sections_parent_id_idx ON wiki_sections (parent_id) WHERE deleted_at IS NULL;

CREATE TABLE wiki_documents (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  section_id UUID NOT NULL REFERENCES wiki_sections(id),
  title VARCHAR(200) NOT NULL,
  content TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at TIMESTAMPTZ
);
CREATE INDEX wiki_documents_section_id_idx ON wiki_documents (section_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS wiki_documents;
DROP TABLE IF EXISTS wiki_sections;
