package stage05

import (
	"context"
	"database/sql"
	"errors"
)

type Employee struct {
	ID, Team string
	Active   bool
}
type Row struct {
	Tenant   string
	Employee Employee
}

func Lookup(ctx context.Context, rows []Row, authenticatedTenant, id string) (Employee, error) {
	if err := ctx.Err(); err != nil {
		return Employee{}, err
	}
	if authenticatedTenant == "" || id == "" {
		return Employee{}, errors.New("missing authenticated scope or ID")
	}
	for _, row := range rows {
		if row.Tenant == authenticatedTenant && row.Employee.ID == id {
			return row.Employee, nil
		}
	}
	return Employee{}, sql.ErrNoRows
}

// Open db with a PostgreSQL driver in the real integration; never interpolate values.
func Query(ctx context.Context, db *sql.DB, authenticatedTenant, id string) (Employee, error) {
	var e Employee
	if authenticatedTenant == "" || id == "" {
		return e, errors.New("missing scope or ID")
	}
	err := db.QueryRowContext(ctx, `SELECT id, team, active FROM employee WHERE tenant=$1 AND id=$2`, authenticatedTenant, id).Scan(&e.ID, &e.Team, &e.Active)
	return e, err
}
