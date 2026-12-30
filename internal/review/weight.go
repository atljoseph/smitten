package review

import (
	"slices"
	"strings"
)

// The weights of a reviewer: how large a model its reader needs. Standard is the one a reviewer gets when
// nothing sets another.
const (
	Light    = "light"
	Standard = "standard"
	Heavy    = "heavy"
)

var weights = []string{Light, Standard, Heavy}

// ValidWeight reports whether name is a weight.
func ValidWeight(name string) bool { return slices.Contains(weights, name) }

// WeightChoice is every weight as prose, for a message: light, standard or heavy.
func WeightChoice() string {
	return strings.Join(weights[:len(weights)-1], ", ") + " or " + weights[len(weights)-1]
}

// Starred writes a weight or a disposition for a person: the value, with a star before it when it is a default,
// which means that neither the reviewer's file, nor the built-in it extends, nor the command set it.
func Starred(value string, isDefault bool) string {
	if isDefault {
		return "*" + value
	}
	return value
}
