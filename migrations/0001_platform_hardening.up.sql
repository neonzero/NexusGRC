-- Phase A hardening migration mirror for the Go bootstrap schema.
-- The prototype still applies schema from services/api/internal/platform/schema.go
-- in local demo mode; this file gives CI/deployment a versioned migration path.

alter table if exists risks add column if not exists created_by text;
alter table if exists risks add column if not exists updated_by text;
alter table if exists risks add column if not exists deleted_at timestamptz;
alter table if exists risks add column if not exists valid_from timestamptz not null default now();
alter table if exists risks add column if not exists valid_to timestamptz;
alter table if exists risks add column if not exists custom_fields jsonb not null default '{}';
alter table if exists risks add column if not exists search_vector tsvector;

alter table if exists controls add column if not exists created_by text;
alter table if exists controls add column if not exists updated_by text;
alter table if exists controls add column if not exists deleted_at timestamptz;
alter table if exists controls add column if not exists valid_from timestamptz not null default now();
alter table if exists controls add column if not exists valid_to timestamptz;
alter table if exists controls add column if not exists custom_fields jsonb not null default '{}';
alter table if exists controls add column if not exists search_vector tsvector;

alter table if exists obligations add column if not exists created_by text;
alter table if exists obligations add column if not exists updated_by text;
alter table if exists obligations add column if not exists deleted_at timestamptz;
alter table if exists obligations add column if not exists valid_from timestamptz not null default now();
alter table if exists obligations add column if not exists valid_to timestamptz;
alter table if exists obligations add column if not exists custom_fields jsonb not null default '{}';
alter table if exists obligations add column if not exists search_vector tsvector;

alter table if exists findings add column if not exists search_vector tsvector;
alter table if exists issues add column if not exists search_vector tsvector;

alter table if exists evidence add column if not exists storage_bucket text not null default 'nexusgrc-evidence';
alter table if exists evidence add column if not exists storage_key text;
alter table if exists evidence add column if not exists uploaded_by text;
alter table if exists evidence add column if not exists uploaded_at timestamptz;
alter table if exists evidence add column if not exists version_history jsonb not null default '[]';
alter table if exists evidence add column if not exists retention_tag text not null default 'standard';
alter table if exists evidence add column if not exists legal_hold boolean not null default false;
alter table if exists evidence add column if not exists approval_status text not null default 'Approved';
alter table if exists evidence add column if not exists expires_at timestamptz;
alter table if exists evidence add column if not exists related_objects jsonb not null default '[]';
alter table if exists evidence add column if not exists custom_fields jsonb not null default '{}';
alter table if exists evidence add column if not exists updated_at timestamptz not null default now();
alter table if exists evidence add column if not exists version int not null default 1;

alter table if exists events add column if not exists actor_role text;
alter table if exists events add column if not exists causation_id text;
alter table if exists events add column if not exists before_hash text;
alter table if exists events add column if not exists after_hash text;
alter table if exists events add column if not exists policy_decision_id text;
alter table if exists events add column if not exists workflow_instance_id text;
alter table if exists events add column if not exists signature text;
alter table if exists events add column if not exists source_ip text;

alter table if exists outbox_events add column if not exists published boolean not null default false;
alter table if exists outbox_events add column if not exists publish_attempts int not null default 0;
alter table if exists outbox_events add column if not exists last_error text;

create table if not exists event_handler_log (
  id text primary key,
  tenant_id text not null,
  event_id text not null references events(id),
  handler_name text not null,
  processed_at timestamptz not null default now(),
  unique(event_id, handler_name)
);

create unique index if not exists ux_relationships_active
  on relationships(tenant_id, source_type, source_id, target_type, target_id, relationship_type)
  where status='Active';

create index if not exists idx_risks_search_vector on risks using gin(search_vector);
create index if not exists idx_controls_search_vector on controls using gin(search_vector);
create index if not exists idx_obligations_search_vector on obligations using gin(search_vector);
create index if not exists idx_findings_search_vector on findings using gin(search_vector);
create index if not exists idx_issues_search_vector on issues using gin(search_vector);

create or replace function nexusgrc_risk_search_vector() returns trigger as $$
begin
  new.search_vector :=
    setweight(to_tsvector('english', coalesce(new.title,'')), 'A') ||
    setweight(to_tsvector('english', coalesce(new.description,'')), 'B') ||
    setweight(to_tsvector('english', coalesce(new.category,'')), 'C') ||
    setweight(to_tsvector('english', coalesce(new.exposure,'')), 'D');
  return new;
end;
$$ language plpgsql;
drop trigger if exists trg_risks_search_vector on risks;
create trigger trg_risks_search_vector before insert or update of title, description, category, exposure on risks
for each row execute function nexusgrc_risk_search_vector();

create or replace function nexusgrc_control_search_vector() returns trigger as $$
begin
  new.search_vector :=
    setweight(to_tsvector('english', coalesce(new.title,'')), 'A') ||
    setweight(to_tsvector('english', coalesce(new.description,'')), 'B') ||
    setweight(to_tsvector('english', coalesce(new.type,'')), 'C') ||
    setweight(to_tsvector('english', coalesce(new.effectiveness,'')), 'D');
  return new;
end;
$$ language plpgsql;
drop trigger if exists trg_controls_search_vector on controls;
create trigger trg_controls_search_vector before insert or update of title, description, type, effectiveness on controls
for each row execute function nexusgrc_control_search_vector();

create or replace function nexusgrc_obligation_search_vector() returns trigger as $$
begin
  new.search_vector :=
    setweight(to_tsvector('english', coalesce(new.title,'')), 'A') ||
    setweight(to_tsvector('english', coalesce(new.requirement,'')), 'B') ||
    setweight(to_tsvector('english', coalesce(new.source,'')), 'C') ||
    setweight(to_tsvector('english', coalesce(new.domain,'')), 'D');
  return new;
end;
$$ language plpgsql;
drop trigger if exists trg_obligations_search_vector on obligations;
create trigger trg_obligations_search_vector before insert or update of title, requirement, source, domain on obligations
for each row execute function nexusgrc_obligation_search_vector();

create or replace function nexusgrc_finding_search_vector() returns trigger as $$
begin
  new.search_vector :=
    setweight(to_tsvector('english', coalesce(new.title,'')), 'A') ||
    setweight(to_tsvector('english', coalesce(new.description,'')), 'B') ||
    setweight(to_tsvector('english', coalesce(new.severity,'')), 'C') ||
    setweight(to_tsvector('english', coalesce(new.status,'')), 'D');
  return new;
end;
$$ language plpgsql;
drop trigger if exists trg_findings_search_vector on findings;
create trigger trg_findings_search_vector before insert or update of title, description, severity, status on findings
for each row execute function nexusgrc_finding_search_vector();

create or replace function nexusgrc_issue_search_vector() returns trigger as $$
begin
  new.search_vector :=
    setweight(to_tsvector('english', coalesce(new.title,'')), 'A') ||
    setweight(to_tsvector('english', coalesce(new.description,'')), 'B') ||
    setweight(to_tsvector('english', coalesce(new.severity,'')), 'C') ||
    setweight(to_tsvector('english', coalesce(new.status,'')), 'D');
  return new;
end;
$$ language plpgsql;
drop trigger if exists trg_issues_search_vector on issues;
create trigger trg_issues_search_vector before insert or update of title, description, severity, status on issues
for each row execute function nexusgrc_issue_search_vector();
