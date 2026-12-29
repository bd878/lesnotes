import type { Builder, Href, Translate } from './builder'
import type { Assets } from '../rendering/assets'

import crop from '../utils/crop'

export default class LayoutBuilder implements Builder {
	private content?: object
	private title = "Les Notes"
	private lang = "en"
	private theme = "light"
	private fontSize = "medium"
	private settings?: object
	private footer?: Record<string, string>

	constructor(
		private readonly href: Href,
		private readonly translate: Translate,
		private readonly assets: Assets,
	) {}

	addPreferences(lang: string, theme: string, fontSize: string) {
		this.lang = lang
		this.theme = theme
		this.fontSize = fontSize

		return this
	}

	addTitle(title: string) {
		this.title = crop(title, 40)

		return this
	}

	addSettings(settings: Builder) {
		this.settings = settings.build()

		return this
	}

	addFooter() {
		this.footer = {
			terms: this.translate("terms"),
			contact: this.translate("contact"),
			docs: this.translate("docs"),
			termsHref: this.href("/terms"),
			contactHref: this.href("/contact"),
			docsHref: this.href("/docs"),
		}

		return this
	}

	addContent(content: Builder) {
		this.content = content.build()

		return this
	}

	build() {
		return {
			content: this.content,
			footer: this.footer,
			settings: this.settings,
			title: this.title,
			lang: this.lang,
			theme: this.theme,
			fontSize: this.fontSize,
			baseURL: this.assets.baseURL,
			manifest: `${this.assets.baseURL}/manifest.json`,
			styles: this.assets.styles,
		}
	}
}
