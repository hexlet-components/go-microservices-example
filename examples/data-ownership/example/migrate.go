package ownership

import (
	"context"
	"github.com/jackc/pgx/v5"
)

// Writers are stopped. Keep the source available until verification succeeds.
func Transfer(ctx context.Context, source, target *pgx.Conn) (int64, error) {
	rows, err := source.Query(ctx, "SELECT audit_id, result_id, findings FROM results ORDER BY audit_id")
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	return target.CopyFrom(ctx, pgx.Identifier{"results"}, []string{"audit_id", "result_id", "findings"}, pgx.CopyFromFunc(func() ([]any, error) {
		if !rows.Next() {
			return nil, rows.Err()
		}
		return rows.Values()
	}))
}
