package unsupportedtype

//genddl:table stream
type Stream struct {
	ID     int64    `db:"id,primarykey"`
	Events chan int `db:"events"`
}
