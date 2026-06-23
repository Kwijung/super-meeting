package auth

import "strings"

type Authenticator interface {
	Authenticate(username, password string) (identity string, ok bool)
}

type staticAuth struct {
	users map[string]string // username -> password
}

func NewStaticAuth(spec string) Authenticator {
	users := make(map[string]string)
	for _, pair := range strings.Split(spec, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		u, p, found := strings.Cut(pair, ":")
		if found {
			users[u] = p
		}
	}
	return &staticAuth{users: users}
}

func (a *staticAuth) Authenticate(username, password string) (string, bool) {
	want, ok := a.users[username]
	if !ok || want != password {
		return "", false
	}
	return username, true
}
