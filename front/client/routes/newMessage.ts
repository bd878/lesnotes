import type { Context } from '../types/context'

import NewMessageBuilder from '../builders/newMessageBuilder'
import ContentBuilder from '../builders/contentBuilder'
import LayoutBuilder from '../builders/layoutBuilder';
import SettingsBuilder from '../builders/settingsBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder'
import MessagesListBuilder from '../builders/messagesListBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'

async function newMessage(ctx: Context) {
	ctx.log.info("--> newMessage")

	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const messageForm = new NewMessageBuilder(ctx.state.href, ctx.state.translate)
	const content = new ContentBuilder()
	const settings = new SettingsBuilder(ctx.state.href, ctx.state.translate)
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const header = new HeaderBuilder(ctx.state.href, ctx.state.translate)
	const auth = new AuthBuilder(ctx.state.href, ctx.state.translate)
	const searchForm = new SearchFormBuilder(ctx.state.href, ctx.state.translate)
	const messagesList = new MessagesListBuilder(ctx.state.href, ctx.state.translate, isMobile, parseInt(LIMIT))
	const messagePath = new MessagePathBuilder(ctx.state.href, isMobile)
	const tree = new MessagesTreeBuilder()

	messagesList
		.addParentName(ctx.state.parentName)
		.addIsAuthed(ctx.state.isAuthed)

	if (!isMobile) {
		content
			.addMessagesTree(
				tree
					.addMessageID(ctx.state.tree.parentID)
					.addMessagePath(messagePath.addPath(ctx.state.messagePath))
					.addList(messagesList.addTree(ctx.state.tree))
			)
	} else {
		content.addMessagePath(messagePath.addPath(ctx.state.messagePath))

		messageForm.addRedirectUrl((ctx.state.parentName ? `/${ctx.state.parentName}/tree` : "/") + ctx.search)
	}

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addSettings(settings.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize))
		.addFooter()
		.addContent(
			content
				.addNewMessageForm(
					messageForm
						.addFilesList([])
						.addMessageName(ctx.state.parentName)
						.addMessageID(ctx.state.tree.parentID)
				)
				.addControlPanel(
					panel.addAuth(auth.addLogout())
				)
				.addHeader(
					header
						.addNewNote(ctx.state.newNoteHref)
						.addSearch(searchForm)
				)
		)

	ctx.body = render("home", layout.build(), isMobile)
	ctx.status = 200

	ctx.log.info("<-- newMessage")
}

export default newMessage
