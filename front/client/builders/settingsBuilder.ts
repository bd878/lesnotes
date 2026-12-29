import type { Builder, Href, Translate } from './builder'

import { languages, themes, fontSizes } from '../preferences'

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
			redirect: this.href(),
			settingsHeader: this.translate("settingsHeader"),
			fontSizeHeader: this.translate("fontSizeHeader"),
			updateButton: this.translate("updateButton"),
			langHeader: this.translate("langHeader"),
			themeHeader: this.translate("themeHeader"),
			themes: themes.map(theme => ({
				theme,
				label: this.translate(theme + "Theme"),
				myTheme: this.theme === theme,
			})),
			fonts: fontSizes.map(font => ({
				font,
				css: { small: "text-sm", medium: "text-lg", large: "text-xl" }[font],
				myFont: this.fontSize === font,
			})),
			langs: languages.map(lang => ({
				lang,
				label: this.translate(lang + "Lang"),
				myLang: this.lang === lang,
			})),
		}
	}
}
