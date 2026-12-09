package assert

import "testing"

func Equal[T comparable](t *testing.T, actual T, expect T) bool {
	t.Helper()

	if actual != expect {
		t.Errorf("\n\texpect:\t%v (%T)\n\tgot: \t%v (%T)\n",
			expect, expect, actual, actual)
		return false
	}

	return true
}
