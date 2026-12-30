package repository

import (
	"database/sql"
	"fmt"
)

// visibleTo는 viewerID가 볼 수 있는 일정만 남기는 WHERE 조건을 만든다.
// 일정을 다른 사람에게 보여주는 쿼리는 모두 이 함수를 써서 규칙이 갈라지지 않게 한다.
//
// "서로 Orbit"은 저장하지 않고 조회할 때 확인하므로, 한쪽이 Orbit을 해제하면 바로 보이지 않는다.
// tasks는 쿼리에서 쓰는 tasks 테이블의 이름 또는 별칭이다. 비로그인이면 viewerID는 빈 문자열이다.
func visibleTo(tasks, viewerID string) (string, sql.NamedArg) {
	condition := fmt.Sprintf(`(
		%[1]s.visibility = 'public'
		OR %[1]s.user_id = @viewer
		OR (%[1]s.visibility = 'mutual'
			AND EXISTS (SELECT 1 FROM orbits o WHERE o.orbiter_id = @viewer AND o.orbited_id = %[1]s.user_id)
			AND EXISTS (SELECT 1 FROM orbits o WHERE o.orbiter_id = %[1]s.user_id AND o.orbited_id = @viewer))
	)`, tasks)
	return condition, sql.Named("viewer", nullableID(viewerID))
}

// nullableID는 빈 ID를 NULL로 바꾼다 (빈 문자열은 uuid로 변환할 수 없다).
func nullableID(id string) any {
	if id == "" {
		return nil
	}
	return id
}
