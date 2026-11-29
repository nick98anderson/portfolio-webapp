# Idea: GitHub details on projects

Projects with a `github_url` should also show details about that repo (stars, language, ...), pulled from the GitHub API.

## Approach: store it, refresh in the background

Don't call GitHub on every `GET /projects`: it's slow, breaks when GitHub is down, and the unauthenticated rate limit is 60 requests/hour.

1. **Fetch on create (build first).** When `POST /projects` has a `github_url`, call the GitHub API and save the details in the database.
2. **Background refresh (later).** A goroutine on a timer (or a separate command) re-fetches every few hours. If GitHub is down, keep the last good data.

Visitors always read from Postgres, so responses stay fast.

## Database

New migration; never edit an applied one. Add columns to `projects`, all nullable since not every project has a repo:

```sql
-- +goose Up
ALTER TABLE projects
    ADD COLUMN github_stars     INT,
    ADD COLUMN github_language  TEXT,
    ADD COLUMN github_synced_at TIMESTAMPTZ; -- when we last fetched; the refresh job uses it to find stale rows

-- +goose Down
ALTER TABLE projects
    DROP COLUMN github_stars,
    DROP COLUMN github_language,
    DROP COLUMN github_synced_at;
```

Alternative if the GitHub data grows (e.g. recent commits): a separate `github_repos` table with `project_id` referencing `projects(id)`.

## Code shape

The GitHub API is another data source next to the database, so it's another dependency of the service, behind an interface so tests can use a fake:

```
handler → service ─┬─→ repo (Postgres, via sqlc)
                   └─→ github client (GitHub API)
```

```go
type svc struct {
    repo   repo.Querier
    github GitHubClient
}
```

The handler never knows GitHub exists.

## Steps

1. `goose create add_github_fields sql -s`, write Up/Down, `goose up`
2. Add an `UpdateProjectGitHub` query in `internal/db/queries/projects.sql`, run `sqlc generate`
3. Write a small GitHub client (`GET https://api.github.com/repos/{owner}/{repo}`)
4. Call it from the service in `CreateProject`
5. Add a GitHub token to `.env` (raises the limit to 5,000 requests/hour)
6. Later: the background refresh job
