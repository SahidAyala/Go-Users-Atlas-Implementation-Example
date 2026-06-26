package users

type MemoryRepository struct {
	users map[string]User
}