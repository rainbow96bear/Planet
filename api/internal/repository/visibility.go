package repository

import (
	"database/sql"
	"fmt"
)

// visibleTo는 viewerID가 볼 수 있는 일정만 남기는 WHERE 조건을 만든다.
// 일정을 다른 사람에게 보여주는 쿼리는 모두 이 함수를 써서 규칙이 갈라지지 않게 한다.
//
// Orbit 관계와 차단은 조회할 때마다 확인하므로, 해제하거나 내보내거나 차단하면 바로 보이지 않는다.
// events는 쿼리에서 쓰는 events 테이블의 이름 또는 별칭이다. 비로그인이면 viewerID는 빈 문자열이다.
func visibleTo(events, viewerID string) (string, sql.NamedArg) {
	condition := fmt.Sprintf(`(
		%[1]s.visibility = 'public'
		OR %[1]s.user_id = @viewer
		OR (%[1]s.visibility = 'orbiters' AND EXISTS (
			SELECT 1 FROM orbits o
			WHERE o.orbiter_id = @viewer AND o.orbited_id = %[1]s.user_id AND o.status = 'accepted'))
	) AND `, events) + notBlocked(events+".user_id")
	return condition, sql.Named("viewer", nullableID(viewerID))
}

// notBlocked는 @viewer와 user 중 누구도 상대를 차단하지 않았을 때 참인 조건이다.
// user는 상대의 ID가 든 컬럼이다. 비로그인이면 @viewer가 NULL이라 항상 참이다.
func notBlocked(user string) string {
	return fmt.Sprintf(`NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_id = @viewer AND b.blocked_id = %[1]s)
			OR (b.blocker_id = %[1]s AND b.blocked_id = @viewer)
	)`, user)
}

// nullableID는 빈 ID를 NULL로 바꾼다 (빈 문자열은 uuid로 변환할 수 없다).
func nullableID(id string) any {
	if id == "" {
		return nil
	}
	return id
}
