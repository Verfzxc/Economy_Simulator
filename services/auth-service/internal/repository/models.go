package repository
import "time"
type User struct {
ID           string    `db:"id"`
Nickname     string    `db:"nickname"`
Login        string    `db:"login"`
PasswordHash string    `db:"password_hash"`
CreatedAt    time.Time `db:"created_at"`
}
