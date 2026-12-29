import type { Context } from '../types/context'

import ContentBuilder from '../builders/contentBuilder'
import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'

async function mobileTree(ctx: Context) {
	ctx.log.info("--> mobileTree")

	const panel = new ControlPanelBuilder()
	const content = new ContentBuilder()
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const header = new HeaderBuilder(ctx.state.href, ctx.state.translate)
	const auth = new AuthBuilder(ctx.state.href, ctx.state.translate)
	const searchForm = new SearchFormBuilder(ctx.state.href, ctx.state.translate)
	const messagePath = new MessagePathBuilder(ctx.state.href, ctx.userAgent.isMobile)
	const messagesList = new MessagesListBuilder(ctx.state.href, ctx.state.translate, ctx.userAgent.isMobile, ctx.state.isTreeOwner, parseInt(LIMIT))
	const tree = new MessagesTreeBuilder()

	if (ctx.state.isAuthed) {
		if (ctx.state.isOwner) {
			header.addNewNote(ctx.state.newNoteHref)
		}

		header.addSearch(searchForm)
		auth.addLogout()
	} else {
		auth.addLogin()

		if (ctx.state.tree.count > 0) {
			searchForm.addMessageName(ctx.state.parentName)
			header.addSearch(searchForm)
		}
	}

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addFooter()
		.addContent(
			content
				.addMessagesTree(
					tree
						.addMessageID(ctx.state.tree.parentID)
						.addMessagePath(messagePath.addPath(ctx.state.messagePath))
						.addList(
							messagesList
								.addParentName(ctx.state.parentName)
								.addTree(ctx.state.tree)
						)
				)
				.addControlPanel(panel.addAuth(auth))
				.addHeader(header)
		)

	ctx.body = render("messageTree", layout.build(), ctx.userAgent.isMobile)
	ctx.status = 200

	ctx.log.info("<-- mobileTree")
}

export default mobileTree
