create table if not exists users (
    id         bigint generated always as identity primary key,
    token_hash bytea not null unique,
    created_at timestamptz not null default now()
);

create table if not exists notes (
    id         bigint generated always as identity primary key,
    user_id    bigint not null references users on delete cascade,
    title      text not null,
    body       text not null,
    created_at timestamptz not null default now()
);
create index if not exists notes_user on notes (user_id);

create table if not exists cards (
    id       bigint generated always as identity primary key,
    note_id  bigint not null references notes on delete cascade,
    question text not null,
    answer   text not null,
    wrong    text[] not null,
    quote    text not null,
    srs      jsonb not null,        -- the scheduler's memory of this card
    due      timestamptz not null,  -- copied out of srs, so it can have an index
    unique (note_id, question)
);
create index if not exists cards_due on cards (due);

create table if not exists reviews (
    id          bigint generated always as identity primary key,
    card_id     bigint not null references cards on delete cascade,
    rating      smallint not null check (rating between 1 and 4),
    reviewed_at timestamptz not null
);

-- One row for every call to a model, also for the calls that failed. It holds
-- no text from the notes or the questions.
create table if not exists attempts (
    id         bigint generated always as identity primary key,
    user_id    bigint not null references users on delete cascade,
    request_id uuid not null,
    position   smallint not null,
    task       text not null,
    need       smallint not null,
    model      text not null,
    tier       smallint not null,
    outcome    text not null check (outcome in ('ok', 'rejected', 'error')),
    reason     text not null,
    latency_ms bigint not null,
    in_tokens  integer not null,
    out_tokens integer not null,
    cost_usd   double precision not null,
    created_at timestamptz not null default now(),
    unique (request_id, position)
);
create index if not exists attempts_user on attempts (user_id, created_at);
