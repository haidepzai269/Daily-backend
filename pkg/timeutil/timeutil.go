package timeutil

import "time"

func NowInVN() time.Time {
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	return time.Now().In(loc)
}

func IsLate(submittedAt time.Time, deadlineHour, deadlineMinute int) bool {
	deadline := time.Date(
		submittedAt.Year(), submittedAt.Month(), submittedAt.Day(),
		deadlineHour, deadlineMinute, 0, 0, submittedAt.Location(),
	)
	return submittedAt.After(deadline)
}
