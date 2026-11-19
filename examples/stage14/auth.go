package stage14

import "errors"

type Principal struct {
	Tenant      string
	Permissions map[string]bool
}

// Principal must originate from verified authentication, never generated text.
func Authorize(p *Principal, resourceTenant, operation string) error {
	if p == nil || p.Tenant == "" || p.Tenant != resourceTenant || !p.Permissions[operation] {
		return errors.New("operation denied")
	}
	return nil
}
