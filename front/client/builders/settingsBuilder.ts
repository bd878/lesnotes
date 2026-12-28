import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'

export default class SettingsBuilder implements Builder {
	private theme = "light"
	private fontSize = "medium"
	private lang = "en"

	constructor(private readonly href: Href, private readonly translate: Translate) {}

	addPreferences(lang: string, theme: string, fontSize: string) {
		this.lang = lang
		this.theme = theme
		this.fontSize = fontSize
		return this
	}

	build() {
		return {
			settingsHeader: this.translate("settingsHeader"),
			fontSizeHeader: this.translate("fontSizeHeader"),
			updateButton: this.translate("updateButton"),
			langHeader: this.translate("langHeader"),
			themeHeader: this.translate("themeHeader"),
			themes: ["dark", "light"].map(theme => ({
				theme, label: this.translate(theme + "Theme"),
				myTheme: this.theme === theme, themeHref: this.href("", { theme }),
			})),
			fonts: [
				{ font: "small", css: "text-sm" },
				{ font: "medium", css: "text-lg" },
				{ font: "large", css: "text-xl" },
			].map(({ font, css }) => ({
				font, css, label: "aA",
				myFont: this.fontSize === font, fontHref: this.href("", { size: font }),
			})),
			langs: ["de", "en", "fr", "ru"].map(lang => ({
				lang, label: this.translate(lang + "Lang"),
				myLang: this.lang === lang, langHref: this.href("", { lang }),
			})),
			font: this.fontSize,
			theme: this.theme,
			lang: this.lang,
		}
	}
}
