package tenancycontract

import (
	"errors"
	"testing"
)

func TestDraftGate(t *testing.T) {
	r := Request{"12345678-1234-1234-1234-123456789012", "sandbox-account", "group:test", "approval:test", true}
	s := Scope{"o-abcdefghij", "ou-abcd-abcdefgh", "organizations"}
	if err := Provision(r, s); !errors.Is(err, ErrLiveDisabled) {
		t.Fatalf("valid request must remain disabled: %v", err)
	}
	if err := Provision(r, Scope{}); err == nil || errors.Is(err, ErrLiveDisabled) {
		t.Fatal("missing scope must fail validation")
	}
	for _, name := range []string{"", "a", "bad/name", "Uppercase", "name-"} {
		bad := r
		bad.Name = name
		if bad.Validate() == nil {
			t.Errorf("accepted name %q", name)
		}
	}
	r.AcceptsIncomplete = false
	if r.Validate() == nil {
		t.Fatal("synchronous request accepted")
	}
	if err := Provision(r, s); err == nil || errors.Is(err, ErrLiveDisabled) {
		t.Fatal("invalid request must fail before the live gate")
	}
}

func TestRequiredRequestFields(t *testing.T) {
	r := Request{"12345678-1234-1234-1234-123456789012", "sandbox-account", "group:test", "approval:test", true}
	for _, mutate := range []func(*Request){
		func(r *Request) { r.InstanceID = "invalid" },
		func(r *Request) { r.Owner = "" },
		func(r *Request) { r.ApprovalReference = "" },
	} {
		bad := r
		mutate(&bad)
		if bad.Validate() == nil {
			t.Fatal("invalid request accepted")
		}
	}
}

func TestInvalidScopes(t *testing.T) {
	for _, scope := range []Scope{
		{"", "ou-abcd-abcdefgh", "organizations"},
		{"o-abcdefghij", "", "organizations"},
		{"o-abcdefghij", "ou-abcd-abcdefgh", "unsupported"},
	} {
		if scope.Validate() == nil {
			t.Fatal("invalid operator scope accepted")
		}
	}
}
