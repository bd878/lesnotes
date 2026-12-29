import credentials from './credentials'

export default function login(login: string, password: string, lang?: string) {
	return credentials("/users/v1/login", login, password, lang)
}
