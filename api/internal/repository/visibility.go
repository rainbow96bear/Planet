package repository

import (
	"database/sql"
	"fmt"
	"strings"
)

// visibleTo는 viewerID가 볼 수 있는 일정만 남기는 WHERE 조건을 만든다.
// 일정을 다른 사람에게 보여주는 쿼리는 모두 이 파일의 조건을 써서 규칙이 갈라지지 않게 한다.
//
// Orbit 관계, 차단, 정지는 조회할 때마다 확인하므로 바뀌면 바로 반영되고, 되돌리면 그대로 돌아온다.
// events는 쿼리에서 쓰는 events 테이블의 이름 또는 별칭이다. 비로그인이면 viewerID는 빈 문자열이다.
func visibleTo(events, viewerID string) (string, sql.NamedArg) {
	condition := fmt.Sprintf(`(
		%[1]s.user_id = @viewer
		OR (%[2]s AND (
			%[1]s.visibility = 'public'
			OR (%[1]s.visibility = 'orbiters' AND EXISTS (
				SELECT 1 FROM orbits o
				WHERE o.orbiter_id = @viewer AND o.orbited_id = %[1]s.user_id AND o.status = 'accepted'))
		))
	)`, events, showable(events))
	return condition, sql.Named("viewer", nullableID(viewerID))
}

// visibleToColumn은 visibleTo와 같지만, 보는 사람이 한 명이 아니라 viewer 컬럼의 사람마다 다를 때 쓴다.
func visibleToColumn(events, viewer string) string {
	condition, _ := visibleTo(events, "")
	return strings.ReplaceAll(condition, "@viewer", viewer)
}

// publicTo는 전체 공개된 일정만 남긴다. 내 일정도 다른 사람에게 보이는 것만 포함한다.
func publicTo(events, viewerID string) (string, sql.NamedArg) {
	condition := fmt.Sprintf("%s.visibility = 'public' AND %s", events, showable(events))
	return condition, sql.Named("viewer", nullableID(viewerID))
}

// showable은 공개 범위와 관계없이 다른 사람에게 보여도 되는 일정인지 확인한다.
// 운영자가 숨겼거나, 작성자가 정지됐거나, @viewer와 차단 관계면 보여주지 않는다.
func showable(events string) string {
	return fmt.Sprintf(`(
		%[1]s.hidden_at IS NULL
		AND EXISTS (SELECT 1 FROM users a WHERE a.id = %[1]s.user_id AND a.user_status = 'active')
		AND %[2]s
	)`, events, notBlocked(events+".user_id"))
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
