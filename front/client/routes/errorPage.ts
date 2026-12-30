import type { Context } from '../types/context'

import ErrorPageBuilder from '../builders/errorPageBuilder'
import i18n from '../i18n'
import { languages } from '../preferences'
import { assets } from '../rendering/assets'
import { render } from '../rendering/renderer'

export default function errorPage(ctx: Context) {
	// Body parsing and authentication can fail before getState runs.
	const lang = ctx.state.lang || ctx.acceptsLanguages(languages) || "en"
	const translate = ctx.state.translate || i18n(lang)
	const status = ctx.status
	const page = new ErrorPageBuilder(translate, assets)

	page
		.addPreferences(lang, ctx.state.theme, ctx.state.fontSize)
		.addStatus(status)

	ctx.body = render("error", page.build(), ctx.userAgent?.isMobile)
	ctx.status = status
}
