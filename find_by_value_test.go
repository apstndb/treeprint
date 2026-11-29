package treeprint

import "testing"

func TestFindByValueRecursesByValue(t *testing.T) {
	tree := New()
	branch := tree.AddBranch("outer").AddBranch("inner")
	metadataMatch := branch.AddMetaBranch("target", "different value")
	valueMatch := branch.AddMetaBranch("different metadata", "target")

	if got := tree.FindByValue("target"); got != valueMatch {
		t.Errorf("FindByValue(target) = %v, want the nested value match", got)
	}
	if got := tree.FindByValue("different metadata"); got != nil {
		t.Errorf("FindByValue(different metadata) = %v, want nil", got)
	}
	if got := tree.FindByMeta("target"); got != metadataMatch {
		t.Errorf("FindByMeta(target) = %v, want the nested metadata match", got)
	}
}
