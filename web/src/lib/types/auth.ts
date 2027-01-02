export interface CreateUserBody {
	username: string;
	nickname: string;
	password: string;
	agreeTerms: boolean;
	agreePrivacy: boolean;
}

export interface CreateOAuthUserBody {
	username: string;
	nickname: string;
	orbitApproval: boolean;
	agreeTerms: boolean;
	agreePrivacy: boolean;
}

// 로컬에서 비밀번호 없이 들어가는 계정
export interface TestAccount {
	username: string;
	nickname: string;
	note: string;
}

export interface CheckUsernameResponse {
	username: string;
	available: boolean;
}

export interface LoginBody {
	username: string;
	password: string;
}

export interface LoginResponse {
	username: string;
	access_token: string;
	refresh_token: string;
}
