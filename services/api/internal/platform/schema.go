package platform

import "context"

func (a *App) applySchema(ctx context.Context) error {
	_, err := a.db.ExecContext(ctx, schemaSQL)
	return err
}

func (a *App) Migrate(ctx context.Context) error {
	return a.applySchema(ctx)
}

const schemaSQL = `
create table if not exists tenants (
  id text primary key,
  name text not null,
  status text not null,
  created_at timestamptz not null default now()
);

create table if not exists users (
  id text primary key,
  tenant_id text not null references tenants(id),
  name text not null,
  email text not null,
  role text not null,
  persona text not null,
  region text not null default 'Global',
  business_unit text not null default 'Enterprise',
  created_at timestamptz not null default now()
);

create table if not exists processes (
  id text primary key,
  tenant_id text not null references tenants(id),
  title text not null,
  owner_id text references users(id),
  business_unit text not null,
  region text not null,
  status text not null,
  created_at timestamptz not null default now()
);

create table if not exists risks (
  id text primary key,
  tenant_id text not null references tenants(id),
  process_id text references processes(id),
  title text not null,
  description text not null,
  owner_id text references users(id),
  business_unit text not null,
  region text not null,
  category text not null,
  inherent_score int not null,
  residual_score int not null,
  exposure text not null,
  trend text not null,
  status text not null,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  valid_from timestamptz not null default now(),
  valid_to timestamptz,
  custom_fields jsonb not null default '{}',
  search_vector tsvector,
  updated_at timestamptz not null default now(),
  version int not null default 1
);

create table if not exists controls (
  id text primary key,
  tenant_id text not null references tenants(id),
  process_id text references processes(id),
  title text not null,
  description text not null,
  owner_id text references users(id),
  business_unit text not null,
  region text not null,
  type text not null,
  frequency text not null,
  classification text not null,
  automation text not null,
  key_control boolean not null,
  status text not null,
  effectiveness text not null,
  last_tested_at timestamptz,
  next_review_at date,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  valid_from timestamptz not null default now(),
  valid_to timestamptz,
  custom_fields jsonb not null default '{}',
  search_vector tsvector,
  updated_at timestamptz not null default now(),
  version int not null default 1
);

create table if not exists obligations (
  id text primary key,
  tenant_id text not null references tenants(id),
  title text not null,
  requirement text not null,
  source text not null,
  domain text not null,
  jurisdiction text not null,
  owner_id text references users(id),
  business_unit text not null,
  region text not null,
  status text not null,
  coverage text not null,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  valid_from timestamptz not null default now(),
  valid_to timestamptz,
  custom_fields jsonb not null default '{}',
  search_vector tsvector,
  updated_at timestamptz not null default now(),
  version int not null default 1
);

create table if not exists relationships (
  id text primary key,
  tenant_id text not null references tenants(id),
  source_type text not null,
  source_id text not null,
  target_type text not null,
  target_id text not null,
  relationship_type text not null,
  status text not null,
  metadata jsonb not null default '{}',
  evidence_refs jsonb not null default '[]',
  approved_by text,
  approved_at timestamptz,
  effective_from date not null default current_date,
  effective_to date,
  created_at timestamptz not null default now(),
  version int not null default 1
);

create index if not exists idx_relationships_source on relationships(tenant_id, source_type, source_id, status);
create index if not exists idx_relationships_target on relationships(tenant_id, target_type, target_id, status);
create index if not exists idx_relationships_type on relationships(tenant_id, relationship_type, status);
create unique index if not exists ux_relationships_active on relationships(tenant_id, source_type, source_id, target_type, target_id, relationship_type) where status='Active';

create table if not exists evidence (
  id text primary key,
  tenant_id text not null references tenants(id),
  title text not null,
  description text not null,
  file_name text not null,
  sensitivity text not null,
  storage_bucket text not null default 'nexusgrc-evidence',
  storage_key text,
  owner_id text references users(id),
  uploaded_by text,
  uploaded_at timestamptz,
  region text not null,
  business_unit text not null,
  version_label text not null,
  version_history jsonb not null default '[]',
  checksum text not null,
  retention_tag text not null default 'standard',
  legal_hold boolean not null default false,
  approval_status text not null default 'Approved',
  expires_at timestamptz,
  related_objects jsonb not null default '[]',
  custom_fields jsonb not null default '{}',
  status text not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  version int not null default 1
);

create table if not exists rcsa_assessments (
  id text primary key,
  tenant_id text not null references tenants(id),
  control_id text not null references controls(id),
  assigned_to text not null references users(id),
  reviewer_id text references users(id),
  status text not null,
  rating text not null,
  due_at date not null,
  submitted_at timestamptz,
  updated_at timestamptz not null default now()
);

create table if not exists audit_engagements (
  id text primary key,
  tenant_id text not null references tenants(id),
  title text not null,
  scope text not null,
  owner_id text references users(id),
  status text not null,
  risk_based_reason text not null,
  starts_at date,
  ends_at date,
  region text not null,
  business_unit text not null,
  updated_at timestamptz not null default now()
);

create table if not exists audit_tests (
  id text primary key,
  tenant_id text not null references tenants(id),
  engagement_id text not null references audit_engagements(id),
  control_id text not null references controls(id),
  title text not null,
  procedure text not null,
  requested_evidence text not null,
  result text not null,
  conclusion text not null,
  status text not null,
  owner_id text references users(id),
  region text not null,
  business_unit text not null,
  performed_at timestamptz,
  updated_at timestamptz not null default now()
);

create table if not exists findings (
  id text primary key,
  tenant_id text not null references tenants(id),
  audit_test_id text references audit_tests(id),
  control_id text references controls(id),
  risk_id text references risks(id),
  obligation_id text references obligations(id),
  title text not null,
  description text not null,
  severity text not null,
  status text not null,
  owner_id text references users(id),
  region text not null,
  business_unit text not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists issues (
  id text primary key,
  tenant_id text not null references tenants(id),
  source_type text not null,
  source_id text not null,
  title text not null,
  description text not null,
  severity text not null,
  status text not null,
  owner_id text references users(id),
  due_at date not null,
  region text not null,
  business_unit text not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists action_plans (
  id text primary key,
  tenant_id text not null references tenants(id),
  issue_id text not null references issues(id),
  title text not null,
  description text not null,
  owner_id text references users(id),
  status text not null,
  due_at date not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists tasks (
  id text primary key,
  tenant_id text not null references tenants(id),
  object_type text not null,
  object_id text not null,
  title text not null,
  description text not null,
  assignee_id text references users(id),
  priority text not null,
  status text not null,
  due_at date not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists events (
  id text primary key,
  tenant_id text not null references tenants(id),
  event_type text not null,
  aggregate_type text not null,
  aggregate_id text not null,
  actor_id text not null,
  actor_role text,
  correlation_id text not null,
  causation_id text,
  before_hash text,
  after_hash text,
  payload jsonb not null default '{}',
  policy_decision_id text,
  workflow_instance_id text,
  signature text,
  source_ip text,
  occurred_at timestamptz not null default now()
);

create index if not exists idx_events_tenant_time on events(tenant_id, occurred_at desc);
create index if not exists idx_events_aggregate on events(tenant_id, aggregate_type, aggregate_id, occurred_at desc);

create table if not exists outbox_events (
  id text primary key,
  tenant_id text not null,
  event_id text not null references events(id),
  published boolean not null default false,
  status text not null default 'pending',
  publish_attempts int not null default 0,
  last_error text,
  created_at timestamptz not null default now(),
  published_at timestamptz
);

create table if not exists event_handler_log (
  id text primary key,
  tenant_id text not null,
  event_id text not null references events(id),
  handler_name text not null,
  processed_at timestamptz not null default now(),
  unique(event_id, handler_name)
);

create table if not exists policy_decisions (
  id text primary key,
  tenant_id text not null references tenants(id),
  actor_id text not null,
  action text not null,
  object_type text not null,
  object_id text not null,
  decision text not null,
  reason text not null,
  created_at timestamptz not null default now()
);

create table if not exists imports (
  id text primary key,
  tenant_id text not null references tenants(id),
  import_type text not null,
  status text not null,
  valid_rows int not null,
  invalid_rows int not null,
  summary jsonb not null default '{}',
  created_by text not null,
  created_at timestamptz not null default now()
);

create table if not exists exports (
  id text primary key,
  tenant_id text not null references tenants(id),
  export_type text not null,
  status text not null,
  record_count int not null,
  payload jsonb not null default '{}',
  created_by text not null,
  created_at timestamptz not null default now()
);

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

update risks set search_vector =
  setweight(to_tsvector('english', coalesce(title,'')), 'A') ||
  setweight(to_tsvector('english', coalesce(description,'')), 'B') ||
  setweight(to_tsvector('english', coalesce(category,'')), 'C') ||
  setweight(to_tsvector('english', coalesce(exposure,'')), 'D')
where search_vector is null;
update controls set search_vector =
  setweight(to_tsvector('english', coalesce(title,'')), 'A') ||
  setweight(to_tsvector('english', coalesce(description,'')), 'B') ||
  setweight(to_tsvector('english', coalesce(type,'')), 'C') ||
  setweight(to_tsvector('english', coalesce(effectiveness,'')), 'D')
where search_vector is null;
update obligations set search_vector =
  setweight(to_tsvector('english', coalesce(title,'')), 'A') ||
  setweight(to_tsvector('english', coalesce(requirement,'')), 'B') ||
  setweight(to_tsvector('english', coalesce(source,'')), 'C') ||
  setweight(to_tsvector('english', coalesce(domain,'')), 'D')
where search_vector is null;
update findings set search_vector =
  setweight(to_tsvector('english', coalesce(title,'')), 'A') ||
  setweight(to_tsvector('english', coalesce(description,'')), 'B') ||
  setweight(to_tsvector('english', coalesce(severity,'')), 'C') ||
  setweight(to_tsvector('english', coalesce(status,'')), 'D')
where search_vector is null;
update issues set search_vector =
  setweight(to_tsvector('english', coalesce(title,'')), 'A') ||
  setweight(to_tsvector('english', coalesce(description,'')), 'B') ||
  setweight(to_tsvector('english', coalesce(severity,'')), 'C') ||
  setweight(to_tsvector('english', coalesce(status,'')), 'D')
where search_vector is null;

alter table tenants enable row level security;
alter table users enable row level security;
alter table processes enable row level security;
alter table risks enable row level security;
alter table controls enable row level security;
alter table obligations enable row level security;
alter table relationships enable row level security;
alter table evidence enable row level security;
alter table rcsa_assessments enable row level security;
alter table audit_engagements enable row level security;
alter table audit_tests enable row level security;
alter table findings enable row level security;
alter table issues enable row level security;
alter table action_plans enable row level security;
alter table tasks enable row level security;
alter table events enable row level security;
alter table outbox_events enable row level security;
alter table policy_decisions enable row level security;
alter table imports enable row level security;
alter table exports enable row level security;
drop policy if exists tenant_isolation on users;
create policy tenant_isolation on users using (tenant_id = current_setting('app.current_tenant', true));
drop policy if exists tenant_isolation on processes;
create policy tenant_isolation on processes using (tenant_id = current_setting('app.current_tenant', true));
drop policy if exists tenant_isolation on risks;
create policy tenant_isolation on risks using (tenant_id = current_setting('app.current_tenant', true));
drop policy if exists tenant_isolation on controls;
create policy tenant_isolation on controls using (tenant_id = current_setting('app.current_tenant', true));
drop policy if exists tenant_isolation on obligations;
create policy tenant_isolation on obligations using (tenant_id = current_setting('app.current_tenant', true));
drop policy if exists tenant_isolation on relationships;
create policy tenant_isolation on relationships using (tenant_id = current_setting('app.current_tenant', true));
drop policy if exists tenant_isolation on evidence;
create policy tenant_isolation on evidence using (tenant_id = current_setting('app.current_tenant', true));
drop policy if exists tenant_isolation on events;
create policy tenant_isolation on events using (tenant_id = current_setting('app.current_tenant', true));
`
