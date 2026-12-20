package conversationmodel

// UserIdentity is a platform user's name and address as a message signs
// with it: a connection's owner (Connection.OwnerIdentity) or the colleague a
// sender belongs to (EmailSender.PlatformUserIdentity). COMPUTED on read from
// the account directory, never stored.
//
// The name parts are first_name / last_name, not account-service's
// given_name / family_name: a template fills them next to
// {{ contact.first_name }}, and the two must read alike there.
type UserIdentity struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	// Name is first and last name joined by a space.
	Name  string `json:"name"`
	Email string `json:"email"`
}
