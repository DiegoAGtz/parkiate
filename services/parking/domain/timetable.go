package domain

// TimetableEntry represents the operating hours for a parking on a given day
type TimetableEntry struct {
	WeekDay   string
	OpenTime  string
	CloseTime string
}
