package auth

type User struct {
	ID   string // identifier from the identity provider
	Name string // human-readable, such as an email address or user principal name
}

var LocalUser User = User{
	ID:   "local",
	Name: "local@example.test",
}
