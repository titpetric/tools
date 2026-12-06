package pathmatch

import (
	"path"
	"strings"
)

const doubleStar = "**"

func Match(pattern, name string) (bool, error) {
	if err := Valid(pattern); err != nil {
		return false, err
	}
	return match(strings.Split(pattern, "/"), strings.Split(name, "/")), nil
}

func Valid(pattern string) error {
	for _, segment := range strings.Split(pattern, "/") {
		if segment == doubleStar {
			continue
		}
		if _, err := path.Match(segment, ""); err != nil {
			return err
		}
	}
	return nil
}

func match(pattern, name []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == doubleStar {
			rest := pattern[1:]
			if len(rest) == 0 {
				return true
			}
			for index := 0; index <= len(name); index++ {
				if match(rest, name[index:]) {
					return true
				}
			}
			return false
		}

		if len(name) == 0 {
			return false
		}

		matched, _ := path.Match(pattern[0], name[0])
		if !matched {
			return false
		}

		pattern, name = pattern[1:], name[1:]
	}

	return len(name) == 0
}
