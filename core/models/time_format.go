package models

import (
	"database/sql/driver"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/utils"
	"fmt"
	"strings"
	"time"
)

const (
	LOCAL_TIME_FORMAT = "2006-01-02 15:04:05"
)

type Time struct {
	time.Time
}

func (t Time) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte{}, nil
	}

	return utils.StringToBytes(fmt.Sprintf("\"%s\"", t.Format(LOCAL_TIME_FORMAT))), nil
}

func (t *Time) UnmarshalJSON(data []byte) error {
	str := string(data)
	if str == "null" {
		return nil
	}

	str = strings.Trim(str, "\"")
	val, err := time.Parse(LOCAL_TIME_FORMAT, str)
	*t = Time{val}
	return err
}

func (t *Time) Scan(value interface{}) error {
	val, ok := value.(time.Time)
	if ok {
		*t = Time{val}
		return nil
	}
	return fmt.Errorf("can not convert %v to timestamp", value)
}

func (t Time) Value() (driver.Value, error) {
	if t.IsZero() {
		return nil, nil
	}
	return t.Time, nil
}
