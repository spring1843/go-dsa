package strings

import (
	"maps"
	"strings"
)

var dbs = []map[string]string{}

// RunDBCommand solves the problem in O(1) time and O(n) space.
func RunDBCommand(cmd string) string {
	splitCmd := strings.Split(cmd, " ")
	switch splitCmd[0] {
	case `SET`:
		set(splitCmd[1], splitCmd[2])
	case `GET`:
		return get(splitCmd[1])
	case `EXISTS`:
		return exists(splitCmd[1])
	case `UNSET`:
		unset(splitCmd[1])
	case `BEGIN`:
		begin()
	case `ROLLBACK`:
		rollback()
	case `COMMIT`:
		commit()
	}
	return ""
}

// current returns the innermost open database, creating the base one on first use.
func current() map[string]string {
	if len(dbs) == 0 {
		dbs = append(dbs, map[string]string{})
	}
	return dbs[len(dbs)-1]
}

func set(key, value string) {
	current()[key] = value
}

func get(key string) string {
	v, ok := current()[key]
	if !ok {
		return "nil"
	}
	return v
}

func exists(key string) string {
	if _, ok := current()[key]; !ok {
		return "false"
	}
	return "true"
}

func unset(key string) {
	delete(current(), key)
}

func begin() {
	dbs = append(dbs, maps.Clone(current()))
}

// rollback and commit do nothing when no transaction is open, leaving only the base database.
func rollback() {
	if len(dbs) > 1 {
		dbs = dbs[:len(dbs)-1]
	}
}

func commit() {
	if len(dbs) > 1 {
		dbs[len(dbs)-2] = dbs[len(dbs)-1]
		rollback()
	}
}
