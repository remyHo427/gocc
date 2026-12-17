package node

import (
	"cc260717/cmd/cc/util"
	"strconv"
	"strings"
)

type Node interface {
	String() string
}

func Join(args ...any) string {
	var sb strings.Builder

	for i, a := range args {
		switch t := a.(type) {
		case Node:
			sb.WriteString(t.String())
		case string:
			sb.WriteString(t)
		case int:
			sb.WriteString(strconv.Itoa(t))
		case int64:
			sb.WriteString(strconv.FormatInt(t, 10))
		case rune:
			sb.WriteRune(t)
		case nil:
			// do nothing
			continue
		default:
			util.Exit_with_printf("cannot stringify unknown value %v (%T)",
				t, t)
			return ""
		}

		if i < len(args)-1 {
			sb.WriteRune(' ')
		}
	}

	return sb.String()
}
func RecJoin(args ...any) string {
	var sb strings.Builder

	sb.WriteRune('(')
	for i, a := range args {
		switch t := a.(type) {
		case Node:
			sb.WriteString(t.String())
		case string:
			sb.WriteString(t)
		case int:
			sb.WriteString(strconv.Itoa(t))
		case int64:
			sb.WriteString(strconv.FormatInt(t, 10))
		case rune:
			sb.WriteRune(t)
		case nil:
			// do nothing
			continue
		default:
			util.Exit_with_printf("cannot stringify unknown value %v (%T)",
				t, t)
			return ""
		}

		if i < len(args)-1 {
			sb.WriteRune(' ')
		}
	}
	sb.WriteRune(')')

	return sb.String()
}
