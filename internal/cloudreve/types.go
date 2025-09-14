package cloudreve

import "database/sql"

type User struct {
	ID         int            `db:"id"`
	Email      string         `db:"email"`
	Nick       string         `db:"nick"`
	Password   sql.NullString `db:"password"`
	GroupUsers int            `db:"group_users"`
}
