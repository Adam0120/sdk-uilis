// Package app 应用信息
package app

import (
	"github.com/Adam0120/sdk-uilis/config"
	"github.com/Adam0120/sdk-uilis/helpers"
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
)

// IsWhiteList ip白名单
func IsWhiteList(c *gin.Context) bool {
	return IsWhiteListStr(c.ClientIP())
}

func IsWhiteListStr(ip string) bool {
	if _, ok := config.GetStringMapString("app.ip_white_list")[ip]; !ok {
		return false
	}
	return true
}

func IsLocal() bool {
	return config.Get("app.env") == "local"
}

func IsProduction() bool {
	return config.Get("app.env") == "prod"
}

func IsTesting() bool {
	return config.Get("app.env") == "testing"
}

// TimenowInTimezone 获取当前时间，支持时区
func TimenowInTimezone() time.Time {
	return time.Now().Local()
}

func StrToTime(t string) int64 {
	i, _ := strconv.ParseInt(t, 10, 64)
	return i
}

func GetStringUnix() string {
	return strconv.FormatInt(TimenowInTimezone().Unix(), 10)
}

func GetStringUnixMilli() string {
	return strconv.FormatInt(TimenowInTimezone().UnixMilli(), 10)
}

func CurrDateTime() string {
	return TimenowInTimezone().Format(time.DateTime)
}

func CurrDate() string {
	return TimenowInTimezone().Format(time.DateOnly)
}

func DateToTime(date string) time.Time {
	theTime, _ := time.ParseInLocation(time.DateOnly, date, time.Local)
	return theTime
}
func DateTimeToTime(date string) time.Time {
	theTime, _ := time.ParseInLocation(time.DateTime, date, time.Local)
	return theTime
}

func UnixToDateTime(unix int64) string {
	return time.Unix(unix, 0).Format(time.DateTime)
}

func CurrDateToUint32() uint32 {
	return helpers.StringToInt32(TimenowInTimezone().Format("20060102"))
}

func LoDate(day int) string {
	return TimenowInTimezone().Add(time.Duration(day*24) * time.Hour).Format(time.DateOnly)
}

func LoDateZh(day int) string {
	return TimenowInTimezone().Add(time.Duration(day*24) * time.Hour).Format("2006年01月02日")
}

// URL 传参 path 拼接站点的 URL
func URL(path string) string {
	return config.Get("app.url") + path
}
