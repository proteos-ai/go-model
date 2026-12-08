package accountmodel

import "time"

// UserLogins counts a user's real sign-ins to one org. LoginCount includes the
// sign-in that returned it, so the first sign-in reads 1.
type UserLogins struct {
	UserId       string    `json:"user_id"`
	OrgId        string    `json:"org_id"`
	LoginCount   int       `json:"login_count"`
	FirstLoginAt time.Time `json:"first_login_at"`
	LastLoginAt  time.Time `json:"last_login_at"`
}
