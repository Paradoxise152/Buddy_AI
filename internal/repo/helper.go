package repo

import "time"

func ptrInt(i int) *int              { return &i }
func ptrString(s string) *string     { return &s }
func ptrTime(t time.Time) *time.Time { return &t }
func ptrInt64(i int64) *int64        { return &i }
