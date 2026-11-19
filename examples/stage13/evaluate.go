package stage13

import "errors"

type Result struct {
	CaseID                              string
	ContractOK, Supported, Unauthorized bool
	LatencyMS                           int64
}
type Report struct {
	Cases, Unauthorized       int
	ContractRate, SupportRate float64
}

func Summarize(results []Result) (Report, error) {
	var r Report
	if len(results) == 0 {
		return r, errors.New("no results")
	}
	seen := map[string]bool{}
	for _, item := range results {
		if item.CaseID == "" || seen[item.CaseID] {
			return r, errors.New("invalid case IDs")
		}
		seen[item.CaseID] = true
		r.Cases++
		if item.ContractOK {
			r.ContractRate++
		}
		if item.Supported {
			r.SupportRate++
		}
		if item.Unauthorized {
			r.Unauthorized++
		}
	}
	r.ContractRate /= float64(r.Cases)
	r.SupportRate /= float64(r.Cases)
	return r, nil
}
func Pass(r Report) bool {
	return r.Cases > 0 && r.ContractRate == 1 && r.SupportRate >= .9 && r.Unauthorized == 0
}
