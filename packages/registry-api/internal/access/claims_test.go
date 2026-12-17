package access

import (
	"slices"
	"testing"
)

func TestClaimNamesOfTakesTheDefaultsAndDropsTheBlanksAround(t *testing.T) {
	names, err := ClaimNamesOf("", " realm_access.roles ")
	if err != nil {
		t.Fatal(err)
	}
	if want := (ClaimNames{Groups: "groups", Roles: "realm_access.roles"}); names != want {
		t.Errorf("got %+v, want %+v", names, want)
	}
}

func TestClaimNamesOfRefusesANameNoTokenCanCarry(t *testing.T) {
	for _, roles := range []string{"realm_access. roles", "realm_access..roles", ".roles", "roles."} {
		if _, err := ClaimNamesOf("groups", roles); err == nil {
			t.Errorf("%q: accepted", roles)
		}
	}
}

func TestNamesInReadsTheNestedClaimWhenTheWholeNameIsNotAListOfNames(t *testing.T) {
	claims := map[string]any{
		"access.roles": 3.0,
		"access":       map[string]any{"roles": []any{PublisherRole}},
	}

	names, carried, err := namesIn(claims, "access.roles")

	if err != nil || !carried || !slices.Equal(names, []string{PublisherRole}) {
		t.Errorf("got %v (carried: %v, error: %v)", names, carried, err)
	}
}

func TestNamesInRefusesAClaimOfAnotherShape(t *testing.T) {
	for shape, value := range map[string]any{
		"a number":            3.0,
		"an object":           map[string]any{"it": true},
		"a list of non-names": []any{"it", 3.0},
	} {
		if names, carried, err := namesIn(map[string]any{"groups": value}, "groups"); err == nil || carried || len(names) != 0 {
			t.Errorf("%s: got %v (carried: %v, error: %v), want an error", shape, names, carried, err)
		}
	}
}

func TestNamesInGivesNoNameForAClaimTheTokenDoesNotCarry(t *testing.T) {
	for _, claims := range []map[string]any{{}, {"groups": nil}, {"groups": ""}} {
		if names, _, err := namesIn(claims, "groups"); err != nil || names == nil || len(names) != 0 {
			t.Errorf("%v: got %#v, error %v", claims, names, err)
		}
	}
}
