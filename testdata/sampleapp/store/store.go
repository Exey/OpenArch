package store

// User is a stored user record.
type User struct {
	ID    string
	Email string
}

// Repo reads and writes users.
type Repo interface {
	Get(id string) (User, error)
}
