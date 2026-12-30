import type { Context } from '../types/context'

import * as is from '../third_party/is'
import LoginBuilder from '../builders/loginBuilder';
import LayoutBuilder from '../builders/layoutBuilder';
import SidebarBuilder from '../builders/sidebarBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'
import trace from '../utils/trace'

async function login(ctx: Context) {
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const content = new LoginBuilder(ctx.state.href, ctx.state.translate)
	const sidebar = new SidebarBuilder(ctx.state.href)

	if (is.notEmpty(ctx.state.error)) {
		content.addError(ctx.state.error)
	}

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addFooter()
		.addContent(
			content
				.addUsername()
				.addPassword()
				.addSubmit()
				.addSidebar(sidebar)

		)

	ctx.body = render("login", layout.build(), ctx.userAgent.isMobile)
	ctx.status = 200;
}

export default trace(login);
