package utils

var UserRole = struct {
	User       string
	Admin      string
	SuperAdmin string
}{
	User:       "user",
	Admin:      "admin",
	SuperAdmin: "super_admin",
}

var Collection = struct {
	User string
	Todo string
}{
	User: "users",
	Todo: "todos",
}
