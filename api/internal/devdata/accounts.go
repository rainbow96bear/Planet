// Package devdata는 로컬에서 여러 상황을 바로 눌러 볼 수 있게 계정과 일정을 넣는다.
// TEST_DATA=true일 때만 쓰고, 배포 환경에서는 이 값이 켜져 있으면 서버가 켜지지 않는다.
package devdata

import (
	"planet/internal/dto"
	"planet/internal/model"
	"time"
)

// 아이디. 아래 표에서 서로를 가리킬 때 쓴다.
const (
	haru     = "test_haru"
	star     = "test_star"
	minji    = "test_minji"
	junho    = "test_junho"
	newcomer = "test_new"
	banned   = "test_banned"
)

type account struct {
	username, nickname, note string
	private                  bool   // 비공개 계정
	banReason                string // 있으면 정지된 계정
}

var accounts = []account{
	{username: haru, nickname: "하루", note: "친구와 일정이 있는 공개 계정"},
	{username: star, nickname: "한별", note: "연예인. 전체 공개 일정이 많은 공개 계정"},
	{username: minji, nickname: "민지", note: "비공개 계정. 받은 Orbit 요청이 있음", private: true},
	{username: junho, nickname: "준호", note: "민지에게 Orbit을 요청한 공개 계정"},
	{username: newcomer, nickname: "새싹", note: "방금 가입해 아무것도 없는 계정"},
	{username: banned, nickname: "정지된사람", note: "정지되어 로그인할 수 없는 계정", banReason: "정지 안내를 확인하기 위한 테스트 계정입니다."},
}

// Accounts는 로그인 화면에서 고를 계정이다.
func Accounts() []dto.TestAccount {
	list := make([]dto.TestAccount, len(accounts))
	for i, a := range accounts {
		list[i] = dto.TestAccount{Username: a.username, Nickname: a.nickname, Note: a.note}
	}
	return list
}

// 왼쪽 사람이 오른쪽 사람을 Orbit한다. 비공개 계정은 accepted가 아니면 요청으로 남는다.
var orbits = []struct {
	from, to string
	accepted bool
}{
	{haru, star, true},
	{junho, star, true},
	{minji, star, true},
	{haru, junho, true},
	{junho, haru, true},
	{haru, minji, true},
	{minji, haru, true},
	{junho, minji, false},
}

type plan struct {
	owner, title, description string
	place, link               string
	visibility                model.Visibility
	day                       int            // 매달 며칠인지
	weekly                    []time.Weekday // 있으면 day 대신 그달의 이 요일마다 반복한다
	start                     string         // 비어 있으면 하루 종일
	hours                     float64
	likes, cheers             []string
	going                     []string // 간다고 한 사람. 그 사람의 달력에도 들어간다
}

const (
	private = model.VisibilityPrivate
	orbiter = model.VisibilityOrbiters
	public  = model.VisibilityPublic
)

// 달마다 한 번 들어간다. 모든 달에 있도록 day는 28 이하로 둔다.
var monthly = []plan{
	{owner: haru, title: "치과", visibility: private, day: 6, start: "15:00", hours: 1},
	{owner: haru, title: "저녁 약속", place: "판교역 1번 출구", visibility: orbiter, day: 14, start: "19:00", hours: 2, likes: []string{minji}},
	{owner: haru, title: "독서 모임", going: []string{minji}, place: "성남시청소년재단", description: "이번 달 책을 읽고 이야기합니다.", visibility: public, day: 21, start: "14:00", hours: 2, likes: []string{junho}, cheers: []string{minji}},
	{owner: haru, title: "휴가", visibility: orbiter, day: 24},
	{owner: haru, title: "아침 운동", visibility: private, weekly: []time.Weekday{time.Monday, time.Wednesday}, start: "07:00", hours: 1},

	{owner: star, title: "앨범 녹음", visibility: private, day: 8, start: "13:00", hours: 5},
	{owner: star, title: "팬미팅", going: []string{minji}, place: "올림픽홀", link: "https://example.com/fanmeeting", description: "번호표는 한 시간 전부터 나눠 드립니다.", visibility: public, day: 12, start: "14:00", hours: 3, likes: []string{haru, junho}},
	{owner: star, title: "연습실 공개", description: "Orbit한 분들께만 알려 드려요.", visibility: orbiter, day: 16, start: "15:00", hours: 2, cheers: []string{haru}},
	{owner: star, title: "단독 콘서트", going: []string{haru, junho}, place: "잠실실내체육관", link: "https://example.com/concert", visibility: public, day: 20, start: "18:00", hours: 3, likes: []string{haru, minji}, cheers: []string{junho}},
	{owner: star, title: "라디오 생방송", visibility: public, weekly: []time.Weekday{time.Friday}, start: "20:00", hours: 2},

	{owner: minji, title: "병원", visibility: private, day: 10, start: "11:00", hours: 1},
	{owner: minji, title: "전시회 관람", visibility: orbiter, day: 17, start: "13:00", hours: 2, likes: []string{haru}},
	{owner: minji, title: "플리마켓 참여", visibility: public, day: 25, start: "10:00", hours: 6},
	{owner: minji, title: "필라테스", visibility: orbiter, weekly: []time.Weekday{time.Tuesday}, start: "19:00", hours: 1},

	{owner: junho, title: "회사 워크숍", visibility: orbiter, day: 13},
	{owner: junho, title: "이사 준비", visibility: private, day: 22, start: "10:00", hours: 3},
	{owner: junho, title: "보드게임 모임", visibility: orbiter, day: 27, start: "18:30", hours: 3},
	{owner: junho, title: "풋살", place: "탄천종합운동장", visibility: public, weekly: []time.Weekday{time.Saturday}, start: "18:00", hours: 2, likes: []string{haru}},

	{owner: banned, title: "정지되면 보이지 않는 일정", visibility: public, day: 15, start: "12:00", hours: 1},
}

// 서버를 켠 날마다 한 번 들어간다. 오늘 화면이 비어 있지 않게 한다.
var daily = []plan{
	{owner: star, title: "방송 출연", place: "온라인 생방송", link: "https://example.com/live", visibility: public, start: "21:00", hours: 1},
	{owner: minji, title: "저녁 산책", place: "율동공원", visibility: orbiter, start: "19:30", hours: 1},
	{owner: junho, title: "점심 약속", visibility: orbiter, start: "12:30", hours: 1},
}

// 푸시와 알림을 기다리지 않고 볼 수 있게, 서버를 켜고 5분 뒤에 알리는 일정
const (
	reminderTitle = "알림 확인용 일정"
	reminderStart = 15 * time.Minute
	remindBefore  = 10
)
