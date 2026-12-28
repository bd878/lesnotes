import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'

type Link = { text: string, href: string }

export default class AuthBuilder implements Builder {
	private logout?: Link
	private signup?: Link
	private login?: Link

	constructor(private readonly href: Href, private readonly translate: Translate) {}

	addLogout() {
		this.logout = { text: this.translate("logout"), href: this.href("/logout") }
		return this
	}

	addSignup() {
		this.signup = { text: this.translate("signup"), href: this.href("/signup") }
		return this
	}

	addLogin() {
		this.login = { text: this.translate("login"), href: this.href("/login") }
		return this
	}

	build() {
		return { logout: this.logout, signup: this.signup, login: this.login }
	}
}
