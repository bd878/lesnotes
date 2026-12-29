import type { Context } from '../types/context'

import MessageEditFormBuilder from '../builders/messageEditFormBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import ContentBuilder from '../builders/contentBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import LayoutBuilder from '../builders/layoutBuilder';
import SettingsBuilder from '../builders/settingsBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import { render } from '../rendering/renderer'
import { assets } from '../rendering/assets'

async function publicMessageEdit(ctx: Context) {
	ctx.log.info("--> publicMessageEdit")

	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const settings = new SettingsBuilder(ctx.state.href, ctx.state.translate)
	const layout = new LayoutBuilder(ctx.state.href, ctx.state.translate, assets)
	const messageForm = new MessageEditFormBuilder(ctx.state.href, ctx.state.translate, DOMAIN)
	const content = new ContentBuilder()
	const header = new HeaderBuilder(ctx.state.href, ctx.state.translate)
	const auth = new AuthBuilder(ctx.state.href, ctx.state.translate)
	const searchForm = new SearchFormBuilder(ctx.state.href, ctx.state.translate)
	const messagePath = new MessagePathBuilder(ctx.state.href, isMobile)
	const messagesList = new MessagesListBuilder(ctx.state.href, ctx.state.translate, isMobile, parseInt(LIMIT))
	const tree = new MessagesTreeBuilder()

	messagesList
		.addParentName(ctx.state.parentName)
		.addIsAuthed(ctx.state.isAuthed)

	if (ctx.state.messageFeatures.hasFeatures()) {
		content.addMessageFeatures(ctx.state.messageFeatures.addNavigation(ctx.state.messageNavigation))
	}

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
	}

	layout
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
		.addTitle(ctx.state.message.title || ctx.state.message.text)
		.addSettings(settings.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize))
		.addFooter()
		.addContent(
			content
				.addMessageEditForm(
					messageForm
						.addRedirectUrl(ctx.state.editHrefRedirect)
						.addCancelHref(ctx.state.editHrefRedirect)
						.addFilesList(ctx.state.message.files)
						.addMessage(ctx.state.message)
				)
				.addHeader(
					header
						.addNewNote(ctx.state.newNoteHref)
						.addSearch(
							searchForm
						)
				)
				.addControlPanel(panel.addAuth(auth.addLogout()))
		)

	ctx.body = render("messageEdit", layout.build(), isMobile)
	ctx.status = 200

	ctx.log.info("<-- publicMessageEdit")
}

export default publicMessageEdit
