package stage16

import "errors"

type Candidate struct {
	Modality, Employee, Application, Access, SourceID string
	Uncertain                                         bool
}
type Request struct{ Status, Employee, Application, Access, SourceID string }

func Normalize(c Candidate, allowed map[string]bool) (Request, error) {
	if c.SourceID == "" || (c.Modality != "text" && c.Modality != "image" && c.Modality != "audio") {
		return Request{}, errors.New("invalid provenance")
	}
	if c.Uncertain || c.Employee == "" || !allowed[c.Application] || (c.Access != "viewer" && c.Access != "editor") {
		return Request{Status: "needs_clarification", SourceID: c.SourceID}, nil
	}
	return Request{"candidate", c.Employee, c.Application, c.Access, c.SourceID}, nil
}
