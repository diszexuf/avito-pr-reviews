create table if not exists teams
(
    team_name text primary key
);

create table if not exists users
(
    user_id   text primary key,
    username  text    not null,
    team_name text    not null references teams (team_name) on delete cascade,
    is_active boolean not null default true
);

create index if not exists idx_users_team_name on users (team_name);
create index if not exists idx_users_active on users (is_active);

create table if not exists pull_requests
(
    pull_request_id   text primary key,
    pull_request_name text not null,
    author_id         text not null references users (user_id),
    status            text not null check (status IN ('OPEN', 'MERGED')),
    created_at        timestamptz default now(),
    merged_at         timestamptz
);

create table if not exists pr_reviewers
(
    pull_request_id text not null references pull_requests (pull_request_id) on delete cascade,
    user_id         text not null references users (user_id),
    primary key (pull_request_id, user_id)
);

create index if not exists idx_pr_reviewers_user_id on pr_reviewers (user_id);