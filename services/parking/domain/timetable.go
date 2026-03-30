package domain

// TimetableEntry represents the operating hours for a parking on a given day
type TimetableEntry struct {
	WeekDay   string `json:"weekDay"`
	OpenTime  string `json:"openTime"`
	CloseTime string `json:"closeTime"`
}
