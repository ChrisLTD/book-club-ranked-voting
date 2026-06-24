-- name: UpsertVote :exec
INSERT INTO votes (voter_name, rankings, created_at, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT(voter_name) DO UPDATE SET
    rankings = excluded.rankings,
    updated_at = excluded.updated_at;

-- name: GetVote :one
SELECT voter_name, rankings, created_at, updated_at
FROM votes
WHERE voter_name = ?;

-- name: GetAllVotes :many
SELECT voter_name, rankings, created_at, updated_at
FROM votes
ORDER BY updated_at DESC;

-- name: GetVoteCount :one
SELECT COUNT(*) as count
FROM votes;

-- name: DeleteVote :exec
DELETE FROM votes
WHERE voter_name = ?;
