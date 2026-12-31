# 신고 처리

신고는 `reports` 테이블에 쌓입니다. 관리 화면은 아직 없어 DB에 직접 접속해 처리합니다.

새 신고가 들어오면 API 서버 로그에 `report received`가 남습니다. 신고 내용은 개인적인 글이라 로그에 적지 않습니다.

## 1. 처리할 신고 보기

```sql
SELECT r.id, r.created_at, r.target_type, r.reason, r.detail, r.snapshot,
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

## 2. 계정 정지

로그인한 기기에서도 나가도록 세션을 함께 지웁니다. 이미 발급된 access token은 최대 15분 동안 유효합니다.

```sql
BEGIN;
UPDATE users SET user_status = 'suspended', ban_reason = '정지 사유', banned_at = now()
WHERE username = '아이디';
DELETE FROM sessions WHERE user_id = (SELECT id FROM users WHERE username = '아이디');
COMMIT;
```

> 정지해도 이미 올린 일정은 공개 범위에 따라 계속 보입니다.

해제하려면 상태를 되돌립니다.

```sql
UPDATE users SET user_status = 'active', ban_reason = '', banned_at = NULL WHERE username = '아이디';
```

## 3. 신고 완료 처리

```sql
UPDATE reports SET resolved_at = now() WHERE id = '신고 ID';
```

완료한 뒤에는 같은 사람이 같은 대상을 다시 신고할 수 있습니다.
