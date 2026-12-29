import type { Context } from '../types/context'

import * as is from '../third_party/is'
import SignupBuilder from '../builders/signupBuilder'
import LayoutBuilder from '../builders/layoutBuilder';
import SettingsBuilder from '../builders/settingsBuilder';
import SidebarBuilder from '../builders/sidebarBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'

async function signup(ctx: Context) {
	ctx.log.info("--> signup")

	const content = new SignupBuilder(ctx.state.href, ctx.state.translate)
	const settings = new SettingsBuilder(ctx.state.href, ctx.state.translate)
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const sidebar = new SidebarBuilder(ctx.state.href)

	if (is.notEmpty(ctx.state.error)) {
		content.addError(ctx.state.error)
	}

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addSettings(settings.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize))
		.addFooter()
		.addContent(
			content
				.addUsername()
				.addPassword()
				.addSubmit()
				.addSidebar(sidebar)
		)

	ctx.body = render("signup", layout.build(), ctx.userAgent.isMobile)
	ctx.status = 200;

	ctx.log.info("<-- signup")
}

export default signup;
