package errcode

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestCodesFollowRules(t *testing.T) {
	statuses := map[byte][]int{'1': {400}, '2': {401, 403}, '3': {404}, '4': {409, 413, 429}, '9': {500, 503}}
	format := regexp.MustCompile(`^[A-Z]{3,5}-[12349]\d{2}$`)
	seen := map[string]bool{}
	for _, c := range All {
		if !format.MatchString(c.ID) || seen[c.ID] {
			t.Errorf("%s: 형식이 틀리거나 겹친다", c.ID)
			continue
		}
		seen[c.ID] = true
		kind := c.ID[strings.Index(c.ID, "-")+1]
		if !slices.Contains(statuses[kind], c.Status) {
			t.Errorf("%s: 상태 %d는 %cxx에 맞지 않는다", c.ID, c.Status, kind)
		}
	}
}

// 코드를 더하고 All이나 문서에 적는 것을 잊지 않게 한다.
func TestCodesAreListedAndDocumented(t *testing.T) {
	source, err := os.ReadFile("errcode.go")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(source), "= Code{"); n != len(All) {
		t.Errorf("코드는 %d개인데 All에는 %d개", n, len(All))
	}
	doc, err := os.ReadFile("../../../docs/ERRORS.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range All {
		if !strings.Contains(string(doc), "| `"+c.ID+"` | "+c.Message+" |") {
			t.Errorf("docs/ERRORS.md에 %s(%s)가 없다", c.ID, c.Message)
		}
	}
}
