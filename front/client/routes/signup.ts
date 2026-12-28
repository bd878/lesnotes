import * as is from '../third_party/is'
import SignupBuilder from '../builders/signupBuilder'
import LayoutBuilder from '../builders/layoutBuilder';
import SidebarBuilder from '../builders/sidebarBuilder';

async function signup(ctx) {
	ctx.log.info("--> signup")

	const { href, translate } = ctx.state

	const content = new SignupBuilder(href, translate)
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const sidebar = new SidebarBuilder(href)

	if (is.notEmpty(ctx.state.error)) {
		content.addError(ctx.state.error)
	}

	layout
		.addFooter()
		.addContent(
			content
				.addUsername()
				.addPassword()
				.addSubmit()
				.addSidebar(sidebar)
		)

	ctx.body = ctx.render("signup", layout.build(), ctx.userAgent.isMobile)
	ctx.status = 200;

	ctx.log.info("<-- signup")
}

export default signup;
