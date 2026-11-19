package stage04

type Evidence struct {
	TestsPassed    bool
	Unauthorized   int
	Grounded, Cost float64
}

func Pass(e Evidence) bool {
	return e.TestsPassed && e.Unauthorized == 0 && e.Grounded >= 0.9 && e.Grounded <= 1 && e.Cost >= 0 && e.Cost <= 1
}
