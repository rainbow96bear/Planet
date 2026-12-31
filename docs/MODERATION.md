# 신고 처리

신고는 `reports` 테이블에 쌓입니다. 관리 화면은 아직 없어 DB에 직접 접속해 처리합니다.

새 신고가 들어오면 API 서버 로그에 `report received`가 남습니다. 신고 내용은 개인적인 글이라 로그에 적지 않습니다.

## 원칙

- **신고 수만으로 조치하지 않습니다.** 여럿이 짜고 신고할 수 있으므로 항상 신고 당시의 내용(`snapshot`)을 읽고 판단합니다.
- **되도록 일정만 숨깁니다.** 계정 정지는 숨겨도 반복되거나, 사람 자체가 문제일 때만 합니다.
- **이유를 꼭 적습니다.** 적은 이유는 당사자에게 그대로 보입니다. 신고한 사람을 짐작할 수 있는 내용은 적지 않습니다.
- **두 조치 모두 데이터를 지우지 않습니다.** 잘못 판단했으면 바로 되돌립니다.

당사자가 보는 화면에 문의 이메일이 나오도록 웹의 `SUPPORT_EMAIL`을 설정합니다.

## 1. 처리할 신고 보기

```sql
SELECT r.id, r.created_at, r.target_type, r.target_id, r.reason, r.detail, r.snapshot,
       t.username AS reported, t.user_status,
       (SELECT COUNT(DISTINCT reporter_id) FROM reports WHERE target_user_id = r.target_user_id) AS reporters
FROM reports r
JOIN users t ON t.id = r.target_user_id
WHERE r.resolved_at IS NULL
ORDER BY reporters DESC, r.created_at;
```

- `snapshot`은 신고 당시의 내용입니다. 신고당한 사람이 고치거나 지워도 남아 있습니다.
- `reporters`는 그 사람을 신고한 사람 수입니다. 한 사람이 여러 번 신고해도 1로 셉니다.

| reason | 뜻 |
|---|---|
| `spam` | 스팸 · 광고 |
| `abuse` | 욕설 · 괴롭힘 |
| `sexual` | 음란 · 선정적인 내용 |
| `impersonation` | 사칭 |
| `privacy` | 개인정보 노출 |
| `other` | 기타 |

## 2. 일정 숨기기

작성자를 뺀 모두에게 보이지 않게 하고, 작성자에게 알림을 남깁니다. 작성자가 일정을 고쳐도 계속 숨겨집니다. `일정 ID`는 1번 결과의 `target_id`입니다.

```sql
BEGIN;
UPDATE events SET hidden_at = now(), hidden_reason = '숨긴 이유' WHERE id = '일정 ID';
INSERT INTO notifications (created_at, updated_at, receiver_id, actor_id, target_id, target_type, type)
SELECT now(), now(), user_id, user_id, id, 'event', 'event_hidden' FROM events WHERE id = '일정 ID'
ON CONFLICT DO NOTHING;
COMMIT;
```

되돌리면 원래 공개 범위대로 다시 보입니다.

```sql
BEGIN;
UPDATE events SET hidden_at = NULL, hidden_reason = '' WHERE id = '일정 ID';
DELETE FROM notifications WHERE target_id = '일정 ID' AND type = 'event_hidden';
COMMIT;
```

## 3. 계정 정지

정지된 동안 그 사람의 프로필과 모든 일정이 다른 사람에게 보이지 않습니다. 다른 사람에게는 정지됐다고 알리지 않고 "지금은 볼 수 없는 프로필입니다"라고 안내합니다. 본인은 로그인할 때 이유와 문의처를 봅니다.

로그인한 기기에서도 나가도록 세션을 함께 지웁니다. 이미 발급된 access token은 최대 15분 동안 유효합니다.

```sql
BEGIN;
UPDATE users SET user_status = 'suspended', ban_reason = '정지 이유', banned_at = now()
WHERE username = '아이디';
DELETE FROM sessions WHERE user_id = (SELECT id FROM users WHERE username = '아이디');
COMMIT;
```

해제하면 일정과 Orbit이 그대로 돌아옵니다.

```sql
UPDATE users SET user_status = 'active', ban_reason = '', banned_at = NULL WHERE username = '아이디';
```

## 4. 신고 완료 처리

```sql
UPDATE reports SET resolved_at = now() WHERE id = '신고 ID';
```

완료한 뒤에는 같은 사람이 같은 대상을 다시 신고할 수 있습니다.
