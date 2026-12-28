import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'

export default class LoginBuilder implements Builder {
	private username?: { usernamePlaceholder: string }
	private password?: { passwordPlaceholder: string }
	private submit?: { href: string, submitText: string, linkText: string }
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
			href: this.href("/signup"),
			linkText: this.translate("signup"),
			submitText: this.translate("login"),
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
			action: this.href("/login"),
			error: this.error,

			username: this.username,
			password: this.password,
			submit: this.submit,
			sidebar: this.sidebar,
		}
	}
}
