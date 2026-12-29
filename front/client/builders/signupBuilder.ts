import type { Builder, Href, Translate } from './builder'

export default class SignupBuilder implements Builder {
	private username?: object
	private password?: object
	private submit?: object
	private sidebar?: object
	private error?: string

	constructor(private readonly href: Href, private readonly translate: Translate) {}

	addUsername() {
		this.username = {
			usernamePlaceholder: this.translate("username"),
		}
		return this
	}

	addPassword() {
		this.password = {
			passwordPlaceholder: this.translate("password"),
		}
		return this
	}

	addSubmit() {
		this.submit = {
			href: this.href("/login"),
			submitText: this.translate("signup"),
			linkText: this.translate("login"),
		}
		return this
	}

	addSidebar(sidebar: Builder) {
		this.sidebar = sidebar.build()
		return this
	}

	addError(error: string) {
		this.error = error
		return this
	}

	build() {
		return {
			action: this.href("/signup"),
			error: this.error,

			username: this.username,
			password: this.password,
			submit: this.submit,
			sidebar: this.sidebar,
		}
	}
}
