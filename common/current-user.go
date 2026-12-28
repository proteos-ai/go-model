package common

import "strings"

// CurrentUser is the sentinel that stands for the signed-in user AS A VALUE —
// "records owned by whoever is looking". Wherever a string value is compared
// against stored data (a record filter's value, a page condition, a
// component prop, a calendar binding, a string literal in the records SQL
// dialect) this token is swapped for the caller's user id per request instead
// of being stored or compared literally.
//
// The `$` prefix is what makes the rule universal: no user id, slug, email or
// ordinary text starts with `$`, so the token is substituted on ANY field
// without consulting the attribute type, and the bare Postgres keyword
// `current_user` (the database role) can never be mistaken for it. The
// write-time default value keeps its own object shape
// (`{"type": "current_user"}`, meta.DefaultValueCurrentUser) — that slot is
// typed already.
const CurrentUser = "$current_user"

// IsCurrentUser reports whether a value is the sentinel. Exact match — no
// trimming or case folding.
func IsCurrentUser(value string) bool {
	return value == CurrentUser
}

// CurrentUserTeams stands for the teams of the signed-in user AS A LIST of
// team slugs: every team they belong to, parent teams included, exactly the
// teams access checks count them in. Next to CurrentUser it spells "mine or
// one of my teams'" on a principal field:
//
//	assigned_to[in]=$current_user|$current_user_teams
//
// A list token: it expands to several values, so it is only valid where the
// operand is a list (in, not_in).
const CurrentUserTeams = "$current_user_teams"

// TeamMembersPrefix starts the token for "whoever belongs to this team":
// `$team_members:<slug>` expands to the ids of the team's members and of every
// team nested below it, plus the slugs of those teams themselves, so it
// matches a user field holding a member and a principal field holding either a
// member or one of the teams. A list token, like CurrentUserTeams.
const TeamMembersPrefix = "$team_members:"

// IsCurrentUserTeams reports whether a value is the CurrentUserTeams token.
// Exact match, like IsCurrentUser.
func IsCurrentUserTeams(value string) bool {
	return value == CurrentUserTeams
}

// TeamMembersToken spells the token for a team's members.
func TeamMembersToken(teamSlug string) string {
	return TeamMembersPrefix + teamSlug
}

// TeamMembersTokenSlug returns the team slug a `$team_members:<slug>` token
// names. ok is false for any other value; a token with nothing after the
// prefix is a token with an empty slug, which callers refuse.
func TeamMembersTokenSlug(value string) (slug string, ok bool) {
	return strings.CutPrefix(value, TeamMembersPrefix)
}

// IsListToken reports whether a value is one of the tokens that expand to a
// list (CurrentUserTeams or a `$team_members:<slug>`). The records API and
// the SQL query endpoint resolve them; every other surface that compares
// filter values refuses them instead of comparing against text that can never
// match.
func IsListToken(value string) bool {
	return IsCurrentUserTeams(value) || strings.HasPrefix(value, TeamMembersPrefix)
}

// IsViewerToken reports whether a value is any token that stands for the
// signed-in user or their teams: CurrentUser or a list token. Surfaces with no
// viewer (a workflow trigger, a write-time rule) refuse all of them alike.
func IsViewerToken(value string) bool {
	return IsCurrentUser(value) || IsListToken(value)
}
