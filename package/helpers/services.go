package helpers

import (
	"fmt"

	"time"

	"github.com/labstack/echo/v4"
	"github.com/patrickmn/go-cache"
)

const aclSuffix = "-acl"

const langSuffix = "-lang"

const lastChangePasswordSuffix = "-lastChangePassword"

const ResponseMsgKey = "respmsg"

type ResponseMessage struct {
	Error   bool     `json:"error"`
	Message []string `json:"message"`
}

type Map map[string]interface{}

func Serve(c echo.Context, data map[string]interface{}) Map {

	data["lang"] = true //Default EN
	data["photo"] = ""
	data[errorMessageKey] = GetErrorMessage(c)
	data[infoMessageKey] = GetInfoMessage(c)
	data[warningMessageKey] = GetWarningMessage(c)

	e, r := GetCache(ResponseMsgKey)
	if r && e != nil {
		errMsg := e.(*ResponseMessage)
		data[ResponseMsgKey] = errMsg
	}
	data["path"] = c.Request().URL.String()
	return data
}

func StoreCache(key string, value interface{}) error {
	if Cache == nil {
		Cache = cache.New(12*time.Hour, 13*time.Hour)
	}
	Cache.Set(key, value, 60*time.Minute)
	return nil
}

func GetCache(key string) (interface{}, bool) {
	return Cache.Get(key)
}

func ClearCache(key string) {
	Cache.Set(key, nil, 1*time.Second)

}

func GetACLKey(email string) string {
	return email + aclSuffix
}

func GetLangKey(email string) string {
	return email + langSuffix
}

func GetLastPasswordChangeKey(email string) string {
	return email + lastChangePasswordSuffix
}

func SetResponseMessage(isError bool, message ...string) error {
	err := &ResponseMessage{
		Error:   isError,
		Message: message,
	}
	return Cache.Add(ResponseMsgKey, err, 500*time.Millisecond)
}

func FormatAndTruncateDate(today time.Time, layout string) (string, time.Time, error) {
	formattedToday := today.Format(layout)

	timeValue, errToday := time.Parse(layout, formattedToday)
	if errToday != nil {
		return "", time.Time{}, fmt.Errorf("error parsing time: %v", errToday)
	}

	truncatedTime := time.Date(timeValue.Year(), timeValue.Month(), timeValue.Day(), 0, 0, 0, 0, timeValue.Location())
	formattedDate := truncatedTime.Format(layout)
	return formattedDate, truncatedTime, nil
}
