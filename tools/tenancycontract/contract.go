// Package tenancycontract validates a draft request; it never invokes AWS.
package tenancycontract

import (
	"errors"
	"regexp"
)

var ErrLiveDisabled = errors.New("tenancy live provisioning is not implemented")

type Request struct {
	InstanceID        string
	Name              string
	Owner             string
	ApprovalReference string
	AcceptsIncomplete bool
}

// Scope is operator configuration, never an arbitrary tenant-supplied override.
type Scope struct {
	OrganizationID     string
	OrganizationalUnit string
	VendingMethod      string
}

func (r Request) Validate() error {
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`).MatchString(r.InstanceID) {
		return errors.New("instance ID must be a canonical UUID")
	}
	if !regexp.MustCompile(`^[a-z][a-z0-9-]{1,38}[a-z0-9]$`).MatchString(r.Name) {
		return errors.New("request name must be lowercase DNS-safe with 3-40 characters")
	}
	if r.Owner == "" || r.ApprovalReference == "" {
		return errors.New("owner and approval reference are required")
	}
	if !r.AcceptsIncomplete {
		return errors.New("asynchronous tenancy creation requires accepts_incomplete")
	}
	return nil
}

func (s Scope) Validate() error {
	if !regexp.MustCompile(`^o-[a-z0-9]{10,32}$`).MatchString(s.OrganizationID) ||
		!regexp.MustCompile(`^ou-[a-z0-9]{4,32}-[a-z0-9]{8,32}$`).MatchString(s.OrganizationalUnit) {
		return errors.New("approved AWS organization and OU are required")
	}
	if s.VendingMethod != "organizations" && s.VendingMethod != "account-factory" {
		return errors.New("approved vending method is required")
	}
	return nil
}

// Provision deliberately fails even for valid input until the provider adapter
// and durable operation store are implemented and independently authorized.
func Provision(r Request, s Scope) error {
	if err := r.Validate(); err != nil {
		return err
	}
	if err := s.Validate(); err != nil {
		return err
	}
	return ErrLiveDisabled
}
