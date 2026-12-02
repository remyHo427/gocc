package node

import (
	"bytes"
	"cc260717/cmd/cc/util"
	"fmt"
)

type Node interface {
	String() string
}

func ToSExpression(args ...any) string {
	var out bytes.Buffer

	out.WriteRune('(')
	for i, a := range args {
		switch t := a.(type) {
		case Node:
			out.WriteString(t.String())
		case string:
			out.WriteString(t)
		case int:
			fmt.Fprintf(&out, "%d", t)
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
	out.WriteRune(')')

	return out.String()
}
