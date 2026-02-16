package webserver

import (
	"fmt"
	"html/template"
	"reflect"
	"sqas/package/lang"
	"sqas/package/time_parser"
	"strconv"

	"strings"
	"time"

	"github.com/foolin/goview"
	"github.com/foolin/goview/supports/echoview-v4"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Renderer fetches the template render
func Renderer() *echoview.ViewEngine {
	gvc := goview.Config{
		Root:      "webserver/systems",
		Extension: ".html",
		Master:    "layouts/master",
		Funcs: template.FuncMap{

			"toInt": func(s string) int {
				i, _ := strconv.Atoi(s)
				return i
			},
			"toInt32": func(s string) int32 {
				i, _ := strconv.Atoi(s)
				return int32(i)
			},
			"intToInt32": func(s int) int32 {
				return int32(s)
			},
			"sub": func(a, b int) int {
				return a - b
			},
			"equal": func(a, b interface{}) bool {
				return a == b
			},

			"nequal": func(a, b interface{}) bool {
				return a != b
			},

			"subi": func(a, b interface{}) int {
				ai := toInt(a)
				bi := toInt(b)
				return ai - bi
			},

			"trans": func(message string) string {
				return lang.Trans(message)
			},
			"add": func(a, b int) int {
				return a + b
			},
			"addInt32": func(a, b int32) int32 {
				return a + b
			},
			"subfloat": func(a, b float32) string {
				return fmt.Sprintf("%0.2f", a-b)

			},
			"addfloat": func(a, b float32) string {
				return fmt.Sprintf("%0.2f", a-b)
			},

			"amountInFloat": func(a float32) string {
				return fmt.Sprintf("%0.2f", a)
			},
			"amountInFloats": func(a float64) string {
				return fmt.Sprintf("%0.2f", a)
			},
			"inc": func(i int32) int32 {
				return i + 1
			},
			"dec": func(i int32) int32 {
				return i - 1
			},
			"mul": func(a, b int32) int32 {
				return a * b
			},
			"copy": func() string {
				return time.Now().Format("2006")
			},
			"date_formatter": func(d string) string {
				return d[0:10]
			},
			"formaldate": func(dateStr string) string {
				t, _ := time.Parse("2006-01-02", dateStr)
				return t.Format("02/01/2006")
			},
			"lengthOfArray": func(arr interface{}) int {
				arrValue := reflect.ValueOf(arr)
				if arrValue.Kind() != reflect.Array && arrValue.Kind() != reflect.Slice {
					return 0
				}
				return arrValue.Len()
			},
			"title": func() string {
				return "CRM"
			},
			"inList": inList,
			"timestamp": func(t time.Time) string {
				return t.Format("02/01/2006 15:04")
			},
			"humanitize": func(t time.Time) string {
				return time_parser.TimeDuration(t)
			},
			"humanizeNumber": func(n int) string {
				return HumanizeNumber(n)
			},
			"menu": func(path string, data ...string) string {
				for _, v := range data {
					if strings.HasPrefix(path, v) {
						return "menu-open"
					}
				}
				return ""
			},
			"contains": func(id int32, data []int32) bool {
				for _, v := range data {
					if v == id {
						return true
					}
				}
				return false
			},
			"active": func(path string, data ...string) string {
				for _, v := range data {
					if strings.HasPrefix(path, v) {
						return "active"
					}
				}
				return ""
			},
			"hasRole": func(roles []string, role string) bool {
				r := hasOne(roles, role)
				return r
			},
			"hasAnyRole": func(roles []string, role ...string) bool {
				r := hasAny(role, roles)
				return r
			},
			"hasPermission": func(permissions []string, permission string) bool {
				p := hasOne(permissions, permission)
				return p
			},
		},

		DisableCache: true,
	}
	return echoview.New(gvc)
}

func hasAny(s1 []string, s2 []string) bool {
	for _, a := range s1 {
		for _, b := range s2 {
			if a == b {
				return true
			}
		}
	}
	return false
}

func hasOne(s1 []string, s2 string) bool {
	for _, s := range s1 {
		if s == s2 {
			return true
		}
	}
	return false
}

func toInt(v interface{}) int {
	switch t := v.(type) {
	case int:
		return t
	case int32:
		return int(t)
	case int64:
		return int(t)
	default:
		return 0
	}
}

func inList(value string, list ...string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

var HumanizeNumber = func(n int) string {
	p := message.NewPrinter(language.English)
	return p.Sprintf("%d", n)
}

func splitWords(s string) []string {
	return strings.Fields(s)
}

func joinWords(words []string, n int) string {
	if len(words) <= n {
		return strings.Join(words, " ")
	}
	return strings.Join(words[:n], " ")
}
