import type { Builder, Href, Translate } from './builder'

export default class MainBuilder implements Builder {
	private sidebar?: object
	private authorization?: { loginHref: string, signupHref: string, login: string, signup: string }

	constructor(private readonly href: Href, private readonly translate: Translate) {}

	addAuthorization() {
		this.authorization = {
			loginHref: this.href("/login"),
			signupHref: this.href("/signup"),
			login: this.translate("login"),
			signup: this.translate("signup"),
		}
		return this
	}

	addSidebar(sidebar: Builder) {
		this.sidebar = sidebar.build()
		return this
	}

	build() {
		return {
			sidebar: this.sidebar,
			authorization: this.authorization,
		}
	}
}
