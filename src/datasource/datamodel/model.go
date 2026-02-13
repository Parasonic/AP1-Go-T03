package datamodel


type StorageGame struct {
	Uuid       string
	Field      [3][3]int
	IsFinished bool
	IsDraw     bool
	Winner     int
}
