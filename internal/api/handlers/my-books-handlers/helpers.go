package mybookshandlers

import "strconv"

func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
func optInt(s string) *int {
	if s == "" {
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &n
}
