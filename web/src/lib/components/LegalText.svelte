<script lang="ts">
	import { page } from '$app/state';
	import { LEGAL_DATE } from '$lib/utils/legal';

	// 가입 화면과 별도 페이지가 같은 글을 보여준다.
	let { doc }: { doc: 'terms' | 'privacy' } = $props();

	const operator = $derived(page.data.operator);
	const [year, month, day] = LEGAL_DATE.split('-').map(Number);
</script>

{#snippet contact()}
	{#if operator?.email}
		<a href="mailto:{operator.email}">{operator.email}</a>
	{:else}
		(준비 중)
	{/if}
{/snippet}

<div class="legal">
	<p class="date">시행일: {year}년 {month}월 {day}일</p>

	{#if doc === 'terms'}
		<h3>제1조 (서비스 소개)</h3>
		<p>
			Planet은 일정을 기록하고 원하는 사람과 공유하는 서비스입니다. 개인 개발자가 무료로 운영하는
			시범 서비스이며, 기능과 운영 방식이 바뀔 수 있습니다.
		</p>

		<h3>제2조 (가입과 계정)</h3>
		<ul>
			<li>카카오 또는 네이버 로그인으로 가입합니다.</li>
			<li>만 14세 이상만 가입할 수 있습니다.</li>
			<li>본인의 계정만 사용해야 하며, 다른 사람의 계정을 무단으로 사용할 수 없습니다.</li>
		</ul>

		<h3>제3조 (하면 안 되는 행위)</h3>
		<ul>
			<li>다른 사람을 사칭하는 행위</li>
			<li>불법 정보나 다른 사람의 권리를 침해하는 내용을 올리는 행위</li>
			<li>욕설, 혐오 표현, 음란물, 스팸 등 다른 사람에게 피해를 주는 행위</li>
			<li>다른 사람의 개인정보를 동의 없이 공개하는 행위</li>
			<li>서비스 운영을 방해하거나 법령을 위반하는 행위</li>
		</ul>

		<h3>제4조 (올린 내용)</h3>
		<p>
			올린 일정과 프로필에 대한 권리와 책임은 올린 사람에게 있습니다. 운영자는 이용자가 정한 공개
			범위에 따라 서비스 안에서 보여주기 위해서만 사용합니다.
		</p>
		<p>
			다른 사람이 자기 일정에 추가한 사본은 추가한 사람의 일정이 되며, 원래 일정을 지워도 남습니다.
		</p>

		<h3>제5조 (신고와 이용 제한)</h3>
		<ul>
			<li>신고가 들어오면 운영자가 내용을 직접 확인합니다.</li>
			<li>
				제3조를 어긴 것으로 판단하면 해당 일정을 다른 사람에게 보이지 않게 하거나 계정 이용을 정지할
				수 있습니다.
			</li>
			<li>
				조치한 이유는 당사자에게 알립니다. 잘못된 조치라고 생각하면 {@render contact()}로 이의를
				제기할 수 있고, 잘못이 확인되면 원래대로 되돌립니다.
			</li>
		</ul>

		<h3>제6조 (변경과 종료)</h3>
		<p>
			서비스를 종료할 때는 데이터를 보관할 수 있도록 미리 서비스 안에서 알립니다. 약관을 바꿀 때도
			시행하기 전에 서비스 안에서 알립니다.
		</p>

		<h3>제7조 (책임의 범위)</h3>
		<p>
			중요한 일정은 다른 곳에도 보관해 주세요. 운영자는 장애 등으로 알림이 늦거나 데이터가 사라진
			경우 법령이 허용하는 범위에서 책임을 지지 않습니다. 다만 운영자의 고의나 중대한 과실이 있으면
			관련 법령에 따릅니다.
		</p>

		<h3>제8조 (준거법)</h3>
		<p>이 약관은 대한민국 법률에 따라 해석하고 적용합니다.</p>
	{:else}
		<p>
			Planet은 「개인정보 보호법」에 따라 이용자의 개인정보를 보호하고, 처리하는 내용을 아래와 같이
			공개합니다.
		</p>

		<h3>1. 수집하는 정보와 이용 목적</h3>
		<table>
			<thead><tr><th>정보</th><th>이용 목적</th></tr></thead>
			<tbody>
				<tr>
					<td>카카오 · 네이버가 주는 회원 고유 번호</td>
					<td>로그인할 때 본인 확인</td>
				</tr>
				<tr><td>아이디, 닉네임, 프로필 사진(선택)</td><td>프로필 표시, 사용자 검색</td></tr>
				<tr>
					<td>일정(이름, 시각, 장소, 링크, 메모), 완료 여부, 공개 범위, 알림 시각</td>
					<td>캘린더 제공, 정한 범위의 사람에게 공유</td>
				</tr>
				<tr><td>Orbit 관계, 반응, 참여 표시, 차단</td><td>일정 공유와 차단</td></tr>
				<tr>
					<td>신고한 이유와 내용, 신고 당시 대상의 내용</td>
					<td>신고 확인과 부정 이용 방지</td>
				</tr>
				<tr><td>푸시 알림을 켠 기기의 알림 주소와 암호화 키</td><td>알림 전송</td></tr>
				<tr>
					<td>로그인 유지 정보, 마지막 로그인 시각, 약관에 동의한 시각</td>
					<td>로그인 유지, 동의 확인</td>
				</tr>
				<tr><td>접속 기록(요청한 주소와 시각, IP 주소)</td><td>오류 확인과 보안</td></tr>
				<tr>
					<td>오류 기록(오류가 난 화면과 내용, 브라우저 종류)</td>
					<td>오류 확인과 수정</td>
				</tr>
			</tbody>
		</table>
		<p>카카오 · 네이버의 비밀번호, 이름, 이메일, 전화번호, 친구 목록은 받거나 저장하지 않습니다.</p>

		<h3>2. 보유 기간과 파기</h3>
		<ul>
			<li>
				탈퇴하면 프로필, 일정, Orbit 관계, 반응, 알림, 차단, 신고 기록을 바로 삭제하며 되돌릴 수
				없습니다.
			</li>
			<li>화면에서 지운 일정은 탈퇴할 때 완전히 삭제합니다.</li>
			<li>로그인 유지 정보는 로그아웃하거나 30일 동안 접속하지 않으면 쓸 수 없게 됩니다.</li>
			<li>접속 기록과 오류 기록은 최대 3개월 보관한 뒤 삭제합니다.</li>
			<li>다른 사람이 자기 일정에 추가한 사본은 그 사람의 일정이므로 남습니다.</li>
		</ul>

		<h3>3. 다른 곳에 제공하거나 맡기는 경우</h3>
		<p>
			개인정보를 팔거나 광고에 쓰지 않습니다. 서비스를 운영하는 데 필요한 아래의 경우만 있습니다.
		</p>
		<ul>
			<li>
				<b>푸시 알림:</b> 알림을 켜면 사용하는 브라우저의 푸시 서비스(Google, Apple, Mozilla, Microsoft)를
				거쳐 전달합니다. 내용은 암호화되어 푸시 서비스가 읽을 수 없습니다.
			</li>
			<li>
				<b>서버 운영:</b> 웹 서버(Cloudflare), API 서버(Google Cloud), 데이터베이스(Supabase) 업체의 시설에
				저장하고 처리합니다.
			</li>
			<li>법령에 따라 수사기관 등이 적법한 절차로 요청하는 경우</li>
		</ul>

		<h3>4. 이용자의 권리</h3>
		<ul>
			<li>프로필과 일정은 언제든 직접 보고 고치거나 지울 수 있습니다.</li>
			<li>프로필 수정 화면에서 바로 탈퇴할 수 있습니다.</li>
			<li>그 밖의 열람, 정정, 삭제, 처리 정지는 아래 연락처로 요청할 수 있습니다.</li>
		</ul>

		<h3>5. 쿠키</h3>
		<p>
			로그인을 유지하는 데 필요한 쿠키만 사용합니다. 광고나 방문 분석을 위한 쿠키는 쓰지 않습니다.
			브라우저에서 쿠키를 막으면 로그인할 수 없습니다.
		</p>

		<h3>6. 안전하게 보호하는 방법</h3>
		<ul>
			<li>모든 통신을 암호화하고, 로그인 정보는 브라우저의 스크립트가 읽을 수 없게 저장합니다.</li>
			<li>로그인 유지 정보는 원문 대신 되돌릴 수 없는 값으로 저장합니다.</li>
			<li>공개 범위 밖의 일정은 서버에서 제외하고 보냅니다.</li>
		</ul>

		<h3>7. 개인정보 보호책임자</h3>
		<p>{operator?.name || 'Planet 운영자'} · {@render contact()}</p>
		<p>
			개인정보 침해에 대한 상담은 개인정보침해신고센터(국번 없이 118, privacy.kisa.or.kr)에서도 받을
			수 있습니다.
		</p>

		<h3>8. 변경 안내</h3>
		<p>이 처리방침을 바꾸면 시행하기 전에 서비스 안에서 알립니다.</p>
	{/if}
</div>

<style>
	.legal {
		color: var(--text-secondary);
		font-size: 0.9375rem;
		line-height: 1.7;
		overflow-wrap: anywhere;
	}
	.date {
		color: var(--text-muted);
		font-size: 0.8125rem;
	}
	h3 {
		margin: var(--space-xl) 0 var(--space-xs);
		color: var(--text-primary);
		font-size: 1rem;
		font-weight: 700;
	}
	p + p {
		margin-top: var(--space-xs);
	}
	ul {
		margin: var(--space-xs) 0;
		padding-left: 1.2rem;
		list-style: disc;
	}
	li + li {
		margin-top: var(--space-2xs);
	}
	table {
		width: 100%;
		margin: var(--space-xs) 0;
		border-collapse: collapse;
		font-size: 0.875rem;
		line-height: 1.5;
	}
	th,
	td {
		padding: var(--space-xs);
		border: 1px solid var(--border);
		text-align: left;
		vertical-align: top;
	}
	th {
		background: var(--surface-alt);
		color: var(--text-primary);
	}
	a {
		color: var(--planet-primary-text);
		text-decoration: underline;
		text-underline-offset: 3px;
	}
</style>
