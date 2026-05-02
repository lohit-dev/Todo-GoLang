package cli

import "testing"

func TestParseDefaultsToHelp(t *testing.T) {
	t.Parallel()

	cmd, err := Parse([]string{"todo"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if cmd.Name != "help" {
		t.Fatalf("Parse() name = %q, want help", cmd.Name)
	}
}

func TestParseNormalizesDoneAlias(t *testing.T) {
	t.Parallel()

	cmd, err := Parse([]string{"todo", "done", "3"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if cmd.Name != "complete" {
		t.Fatalf("Parse() name = %q, want complete", cmd.Name)
	}
	if len(cmd.Args) != 1 || cmd.Args[0] != "3" {
		t.Fatalf("Parse() args = %#v, want [\"3\"]", cmd.Args)
	}
}
