package repository
import "time"
type Metric struct {
ID         string    `db:"id"`
MetricName string    `db:"metric_name"`
Value      float64   `db:"value"`
CreatedAt  time.Time `db:"created_at"`
}
