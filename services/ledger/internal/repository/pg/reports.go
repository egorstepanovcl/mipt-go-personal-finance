package pg

import "context"

func (r *Repository) Categories(ctx context.Context, from, to string) ([]string, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT DISTINCT category FROM expenses WHERE date BETWEEN $1 AND $2 ORDER BY category`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make([]string, 0)
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, err
		}
		values = append(values, category)
	}
	return values, rows.Err()
}

func (r *Repository) SumPeriod(ctx context.Context, category, from, to string) (int64, error) {
	var sum int64
	err := r.q.QueryRowContext(ctx, `SELECT (COALESCE(SUM(amount),0)*100)::bigint FROM expenses WHERE category=$1 AND date BETWEEN $2 AND $3`, category, from, to).Scan(&sum)
	return sum, err
}
