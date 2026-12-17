package access

import (
	"fmt"
	"strings"
)

// ClaimNames says where the identity provider writes the caller's groups and roles in a token: each is the name of a
// claim, or a path of names separated by dots when the claim is nested, such as "access.roles".
type ClaimNames struct {
	Groups string
	Roles  string
}

// DefaultClaimNames are the most common names: neither claim is standard.
var DefaultClaimNames = ClaimNames{Groups: "groups", Roles: "roles"}

// ClaimNamesOf takes the default for a name left empty, and refuses a name no token can carry: such a name would
// give nobody a group or a role, without any error.
func ClaimNamesOf(groups, roles string) (ClaimNames, error) {
	names := ClaimNames{Groups: strings.TrimSpace(groups), Roles: strings.TrimSpace(roles)}
	if names.Groups == "" {
		names.Groups = DefaultClaimNames.Groups
	}
	if names.Roles == "" {
		names.Roles = DefaultClaimNames.Roles
	}
	for _, name := range []string{names.Groups, names.Roles} {
		for _, segment := range strings.Split(name, ".") {
			if segment == "" || segment != strings.TrimSpace(segment) {
				return ClaimNames{}, fmt.Errorf("claim name %q: a name between two dots is empty, or starts or ends with a blank", name)
			}
		}
	}
	return names, nil
}

// namesIn is the list of names a claim holds, empty and not carried when the token does not have it: a person in no
// group, or with no role, gets no claim at all. The whole name is tried before the path, since a claim may be named
// by a URL, dots included. A claim of another shape is an error rather than no name: the caller would lose its
// groups or its roles without anything saying why.
func namesIn(claims map[string]any, claim string) (names []string, carried bool, err error) {
	for _, value := range []any{claims[claim], valueAt(claims, strings.Split(claim, "."))} {
		if value == nil {
			continue
		}
		names, shapeErr := namesOfClaim(value)
		if shapeErr == nil {
			return names, true, nil
		}
		err = fmt.Errorf("claim %s %w", claim, shapeErr)
	}
	return []string{}, false, err
}

// namesOfClaim also reads a single name: some identity providers write a string when the list has one item. A string
// is never split, since a name may hold a blank or a comma.
func namesOfClaim(value any) ([]string, error) {
	switch value := value.(type) {
	case string:
		if value == "" {
			return []string{}, nil
		}
		return []string{value}, nil
	case []any:
		names := make([]string, 0, len(value))
		for _, item := range value {
			name, isName := item.(string)
			if !isName {
				return nil, fmt.Errorf("lists %s, want only names", shapeOf(item))
			}
			names = append(names, name)
		}
		return names, nil
	}
	return nil, fmt.Errorf("is %s, want a list of names", shapeOf(value))
}

// shapeOf never shows the value itself: a token is the caller's, its content does not belong in an error.
func shapeOf(value any) string {
	switch value.(type) {
	case string:
		return "a string"
	case float64:
		return "a number"
	case bool:
		return "a boolean"
	case []any:
		return "a list"
	case map[string]any:
		return "an object"
	}
	return "a null"
}

func valueAt(claims map[string]any, path []string) any {
	var value any = claims
	for _, name := range path {
		object, isObject := value.(map[string]any)
		if !isObject {
			return nil
		}
		value = object[name]
	}
	return value
}
