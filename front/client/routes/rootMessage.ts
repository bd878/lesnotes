import type { Context } from '../types/context'

import MessageViewBuilder from '../builders/messageViewBuilder';
import ContentBuilder from '../builders/contentBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'

async function rootMessage(ctx: Context) {
	ctx.log.info("--> rootMessage")

	const panel = new ControlPanelBuilder()
	const content = new ContentBuilder()
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const view = new MessageViewBuilder(ctx.state.href, DOMAIN, ctx.state.isOwner)
	const header = new HeaderBuilder(ctx.state.href, ctx.state.translate)
	const auth = new AuthBuilder(ctx.state.href, ctx.state.translate)
	const searchForm = new SearchFormBuilder(ctx.state.href, ctx.state.translate)
	const messagePath = new MessagePathBuilder(ctx.state.href, ctx.userAgent.isMobile)
	const messagesList = new MessagesListBuilder(ctx.state.href, ctx.state.translate, ctx.userAgent.isMobile, ctx.state.isTreeOwner, parseInt(LIMIT))
	const tree = new MessagesTreeBuilder()

	messagesList.addParentName(ctx.state.parentName)

	if (ctx.userAgent.isMobile) {
		content.addMessagePath(messagePath.addPath(ctx.state.messagePath || []))
	} else {
		content.addMessagesTree(tree.addList(messagesList.addTree(ctx.state.tree)))
	}

	if (ctx.state.messageFeatures.hasFeatures()) {
		content.addMessageFeatures(ctx.state.messageFeatures.addNavigation(ctx.state.messageNavigation))
	}

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addTitle(ctx.state.message.title || ctx.state.message.text)
		.addFooter()
		.addContent(
			content
				.addMessageView(
					view
						.addDeleteRedirectUrl(ctx.state.deleteRedirectUrl)
						.addRedirectUrl("")
						.addMessageEditHref(ctx.state.messageEditHref)
						.addMessage(ctx.state.message)
				)
				.addHeader(
					header
						.addNewNote(ctx.state.newNoteHref)
						.addSearch(searchForm)
				)
				.addControlPanel(panel.addAuth(auth.addLogout()))
		)

	ctx.body = render("message", layout.build(), ctx.userAgent.isMobile)
	ctx.status = 200

	ctx.log.info("<-- rootMessage")
}

export default rootMessage;
