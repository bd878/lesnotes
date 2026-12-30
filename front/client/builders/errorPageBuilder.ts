import type { Builder, Translate } from './builder'
import type { Assets } from '../rendering/assets'

export default class ErrorPageBuilder implements Builder {
	private status = 500
	private lang = "en"
	private theme?: string
	private fontSize?: string

	constructor(
		private readonly translate: Translate,
		private readonly assets: Assets,
	) {}

	addPreferences(lang: string, theme: string, fontSize: string) {
		this.lang = lang
		this.theme = theme
		this.fontSize = fontSize

		return this
	}

	addStatus(status: number) {
		this.status = status

		return this
	}

	build() {
		const message = this.translate("error" + this.status) || this.translate(this.status >= 500 ? "error500" : "error400")

		return {
			...this.assets,
			lang: this.lang,
			theme: this.theme || "light",
			fontSize: this.fontSize || "medium",
			title: this.status + " · Les Notes",
			status: this.status,
			message,
			home: this.translate("errorHome"),
			login: this.status === 401 && this.translate("login"),
		}
	}
}
