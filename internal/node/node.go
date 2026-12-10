package node

import (
	"bytes"
	"cc260717/cmd/cc/util"
	"strconv"
)

type Node interface {
	String() string
}

func Join(recursive bool, args ...any) string {
	var out bytes.Buffer

	if recursive {
		out.WriteRune('(')
	}
	for i, a := range args {
		switch t := a.(type) {
		case Node:
			out.WriteString(t.String())
		case string:
			out.WriteString(t)
		case int:
			out.WriteString(strconv.Itoa(t))
		case rune:
			out.WriteRune(t)
		case nil:
			// do nothing
		default:
			util.Exit_with_printf("cannot stringify unknown value %v (%T)",
				t, t)
			return ""
		}

		if i < len(args)-1 {
			out.WriteRune(' ')
		}
	}
	if recursive {
		out.WriteRune(')')
	}

	return out.String()
}
