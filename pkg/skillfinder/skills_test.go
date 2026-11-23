package skillfinder

import (
	"fmt"
	"strings"
	"testing"
)

func TestSkillFinder(t *testing.T) {
	got := FindSkills()
	for _, v := range got {
		println(fmt.Sprintf("skill found: %q => %s", v[0], v[1]))
		if strings.HasSuffix(v[0], ".md") {
			t.Fatal("found md name")
		}
		if !strings.HasSuffix(v[1], ".md") {
			t.Fatal("found not-md path")
		}
	}
}
