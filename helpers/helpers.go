// Package helpers 存放辅助方法
package helpers

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	json "github.com/json-iterator/go"
	"github.com/xxtea/xxtea-go/xxtea"
	"math/rand"
	"net/url"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var RSend = rand.New(rand.NewSource(time.Now().UnixMicro()))

// Empty 类似于 PHP 的 empty() 函数
func Empty(val interface{}) bool {
	if val == nil {
		return true
	}
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.String, reflect.Array:
		return v.Len() == 0
	case reflect.Map, reflect.Slice:
		return v.Len() == 0 || v.IsNil()
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Ptr:
		return v.IsNil()
	}
	return reflect.DeepEqual(val, reflect.Zero(v.Type()).Interface())
}

// MicrosecondsStr 将 time.Duration 类型（nano seconds 为单位）
// 输出为小数点后 3 位的 ms （microsecond 毫秒，千分之一秒）
func MicrosecondsStr(elapsed time.Duration) string {
	return fmt.Sprintf("%.3f", float64(elapsed.Nanoseconds())/1e6)
}

// RandomNumber 生成长度为 length 随机数字字符串
func RandomNumber(length int) string {
	table := [...]byte{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}
	b := make([]byte, length)
	for i := 0; i < len(b); i++ {
		b[i] = table[RSend.Intn(len(table))]
	}
	return string(b)
}

// 获取10位以下的随机数
func RandInt(n int) string {
	s := strconv.FormatInt(RSend.Int63n(9999999999), 10)
	n1 := len(s)
	if n1 < n {
		for i := 0; i < n-n1; i++ {
			s += "6"
		}
	}
	return s[:n]
}

func RandSliceValue(xs []string) string {
	return xs[RSend.Intn(len(xs))]
}

// FirstElement 安全地获取 args[0]，避免 panic: runtime error: index out of range
func FirstElement(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

// RandomString 生成长度为 length 的随机字符串
func RandomString(length int) string {
	letters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := make([]byte, length)
	for i := range b {
		b[i] = letters[RSend.Intn(len(letters))]
	}
	return string(b)
}

func RandomStrAndInt(length int) string {
	letters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = letters[RSend.Intn(len(letters))]
	}
	return string(b)
}

// Md5String 根据字符串生成MD5码
func Md5String(str string) string {
	ctx := md5.New()
	ctx.Write([]byte(str))
	return hex.EncodeToString(ctx.Sum(nil))
}

func HMACSHA1(value, keyStr string) string {
	mac := hmac.New(sha1.New, []byte(keyStr))
	mac.Write([]byte(value))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func XXTEA(data, key string) string {
	return hex.EncodeToString(xxtea.Encrypt([]byte(data), []byte(key)))
}

// ToUpper 字符串转大写
func ToUpper(str string) string {
	return strings.ToUpper(str)
}

// HMACSHA1Hex HMAC-SHA1签名
func HMACSHA1Hex(value, keyStr string) string {
	mac := hmac.New(sha1.New, []byte(keyStr))
	mac.Write([]byte(value))
	return ToUpper(hex.EncodeToString(mac.Sum(nil)))
}

// 秒
func UnixToString(u string) string {
	return time.Unix(int64(StringToInt(u)), 0).Format("2006-01-02 15:04:05")
}

// 毫秒
func UnixMToString(u string) string {
	return time.Unix(int64(StringToInt(u))/1000, 0).Format("2006-01-02 15:04:05")
}

func StringToInt(str string) int {
	m, _ := strconv.Atoi(str)
	return m
}

func StringToInt64(str string) int64 {
	m, _ := strconv.Atoi(str)
	return int64(m)
}

func StringToInt32(str string) uint32 {
	m, _ := strconv.ParseUint(str, 10, 32)
	return uint32(m)
}
func StringToIntU64(str string) uint64 {
	m, _ := strconv.ParseUint(str, 10, 32)
	return m
}

func StringToFloat64(str string) float64 {
	m, _ := strconv.ParseFloat(str, 64)
	return m
}

func StructToMapInterface(obj interface{}, tagName string) map[string]interface{} {
	objMap := make(map[string]interface{})
	objValue := reflect.ValueOf(obj)
	objType := objValue.Type()
	for i := 0; i < objValue.NumField(); i++ {
		objMap[objType.Field(i).Tag.Get(tagName)] = fmt.Sprintf("%v", objValue.Field(i))
	}
	return objMap
}

// StructToMapString 结构体转map[string]string
func StructToMapString(obj interface{}, tagName string) map[string]string {
	objMap := make(map[string]string)
	objValue := reflect.ValueOf(obj)
	objType := objValue.Type()
	for i := 0; i < objValue.NumField(); i++ {
		objMap[objType.Field(i).Tag.Get(tagName)] = fmt.Sprintf("%v", objValue.Field(i))
	}
	return objMap
}

func SortMapString(params map[string]string) string {
	var str string
	keys := make([]string, 0)
	for k, _ := range params {
		if k == "sign" || k == "-" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys) // 对键进行排序
	for _, k := range keys {
		str += params[k]
	}
	return str
}

func SortMapKeyString(params map[string]interface{}) string {
	var str string
	keys := make([]string, 0)
	for k, _ := range params {
		if k == "sign" || k == "-" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys) // 对键进行排序
	for _, k := range keys {
		str += k + "=" + fmt.Sprintf("%v", params[k]) + "&"
	}
	return str[:len(str)-1]
}

func JsonToMapString(str string) map[string]string {
	var m map[string]interface{}
	err := json.Unmarshal([]byte(str), &m)
	if err != nil {
		panic("JsonToAny error" + err.Error())
	}
	n := make(map[string]string, len(m))
	for k, v := range m {
		n[k] = fmt.Sprintf("%v", v)
	}
	return n
}

func JsonToStruct(jsonStr string, obj interface{}) error {
	return json.Unmarshal([]byte(jsonStr), obj)
}

func ToJson(item interface{}) string {
	res, err := json.Marshal(item)
	if err != nil {
		panic(err)
	}
	return string(res)
}
func ToJsonByte(item interface{}) []byte {
	res, err := json.Marshal(item)
	if err != nil {
		panic(err)
	}
	return res
}

// Divide 分转成元
func Divide(a int) float64 {
	num1, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", float64(a)/100), 64)
	return num1
}

// ReDivide 元转成分
func ReDivide(s string) int {
	return int(StringToFloat64(s) * 100)
}

func DivideToString(a int) string {
	return fmt.Sprintf("%.2f", float64(a)/100)
}

func GetBetweenDates(sDate, eDate string) []string {
	var d []string
	if eDate < sDate {
		return d
	}
	timeFormatTpl := "2006-01-02"
	date, err := time.Parse(timeFormatTpl, sDate)
	if err != nil {
		return d
	}
	d = append(d, sDate)
	for {
		date = date.AddDate(0, 0, 1)
		sDateStr := date.Format(timeFormatTpl)
		d = append(d, sDateStr)
		if sDateStr == eDate {
			break
		}
	}
	return d
}

func CheckPassLevel(pass string, l int) error {
	if pass == "" {
		return nil
	}
	level := 0
	patternList := []string{`[0-9]+`, `[a-z]+`, `[A-Z]+`, `[~!@#$%^&*?_-\.]+`}
	for _, pattern := range patternList {
		match, _ := regexp.MatchString(pattern, pass)
		if match {
			level++
		}
	}
	// 如果最终密码强度低于要求的最低强度，返回并报错
	if level < l {
		return fmt.Errorf("密码安全等级不够,数字字母大写小写及符号最少包含 %d 种", l)
	}
	return nil
}

// CheckMobile 检验手机号
func CheckMobile(phone string) bool {
	regRuler := `^1[3456789]{1}\d{9}$`
	reg := regexp.MustCompile(regRuler)
	return reg.MatchString(phone)
}

func MapToQueryString(params map[string]interface{}) string {
	data := url.Values{}
	for key, value := range params {
		data.Add(key, fmt.Sprintf("%v", value))
	}
	return data.Encode()
}

// CheckIllegalCharacter 检验非法字符
func CheckIllegalCharacter(text string) bool {
	reg := regexp.MustCompile("^[a-zA-Z0-9\u4e00-\u9fa5]{2,6}$")
	return !reg.MatchString(text)
}
