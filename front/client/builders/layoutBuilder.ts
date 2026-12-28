import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'
import type { Assets } from '../rendering/assets'
import crop from '../utils/crop'

export default class LayoutBuilder implements Builder {
	private header?: object
	private content?: object
	private title = "Les Notes"
	private lang = "en"
	private theme = "light"
	private fontSize = "medium"
	private scripts: string[] = []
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

	addHeader(header: Builder) {
		this.header = header.build()
		return this
	}

	addTitle(title: string) {
		this.title = crop(title, 40)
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

	addContent(content: Builder & { scripts?: string[] }) {
		this.content = content.build()
		this.scripts = content.scripts ?? []
		return this
	}

	build() {
		return {
			header: this.header,
			content: this.content,
			footer: this.footer,
			title: this.title,
			lang: this.lang,
			theme: this.theme,
			fontSize: this.fontSize,
			scripts: this.scripts.map(path => this.assets.baseURL + path),
			manifest: `${this.assets.baseURL}/manifest.json`,
			styles: this.assets.styles,
		}
	}
}
