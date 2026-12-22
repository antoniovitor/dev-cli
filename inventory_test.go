package main

import "testing"

func TestReadInventory(t *testing.T) {
	boxes, err := ReadInventory([]byte(`[{"name":"api","status":"stopped","workspace":{"host_path":"/projects/api"}},{"name":"web","workspace_dir":"/projects/web"}]`))
	if err != nil || len(boxes) != 2 || boxes[0].Workspace != "/projects/api" || boxes[1].Workspace != "/projects/web" {
		t.Fatal(boxes, err)
	}
	for _, bad := range []string{"", "null", "{}", "[{}]", `{"sandboxes":null}`} {
		if _, err := ReadInventory([]byte(bad)); err == nil {
			t.Fatalf("unsafe inventory accepted: %s", bad)
		}
	}
}
