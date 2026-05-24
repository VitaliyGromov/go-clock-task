package time

func ReverseTime(h int8, m int8) (int8, int8) {
	var max_minutes int8 = 60
	var max_hours int8 = 12

	new_hours := max_hours - h
	new_minutes := max_minutes - m

	if new_minutes == max_minutes {
		new_minutes = 0
	}

	return int8(new_hours), int8(new_minutes)
}
