package todo

import (
	"note/internal/model"
	"testing"
)

func TestDetailPermissionsForCurrentActor(t *testing.T) {
	item := model.Todo{ID: 1, CreatorID: 1, Members: []model.TodoMember{{UserID: 1, Role: model.TodoEditor}, {UserID: 2, Role: model.TodoViewer}, {UserID: 3, Role: model.TodoEditor}}}
	for _, tc := range []struct {
		actor uint
		role  string
		count int
	}{{1, "editor", 3}, {2, "viewer", 0}, {3, "editor", 0}} {
		response := newTodoDetailResponse(item, tc.actor)
		if string(response.MyRole) != tc.role || len(response.MemberRoles) != tc.count {
			t.Fatalf("actor %d: %+v", tc.actor, response)
		}
	}
}
