import credentials from './credentials'

export default function signup(login: string, password: string, lang?: string) {
	return credentials("/users/v1/signup", login, password, lang)
}
