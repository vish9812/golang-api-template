create table if not exists profile (
	id uuid primary key,
	email text not null unique,
	full_name text not null,
	avatar bytea,
	created_at timestamp not null default (timezone('utc', now())),
	updated_at timestamp not null default (timezone('utc', now()))
);

create table if not exists auth (
	id uuid primary key,
	profile_id uuid not null references profile(id) on delete cascade,
	provider text not null,
	provider_user_id text not null,
	password_hash text null, -- null if provider is not 'email'
	created_at timestamp not null default (timezone('utc', now())),
	updated_at timestamp not null default (timezone('utc', now()))
);

create index if not exists auth_idx_profile_id on auth(profile_id);
create unique index if not exists auth_idx_unq_provider_user on auth(provider, provider_user_id);
