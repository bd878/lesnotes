import MessageEditFormBuilder from '../builders/messageEditFormBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import MessageContentBuilder from '../builders/messageContentBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';

async function publicMessageEdit(ctx) {
	ctx.log.info("--> publicMessageEdit")

	const { href, translate } = ctx.state
	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const messageForm = new MessageEditFormBuilder(href, translate, DOMAIN)
	const content = new MessageContentBuilder()
	const header = new HeaderBuilder(href, translate)
	const auth = new AuthBuilder(href, translate)
	const searchForm = new SearchFormBuilder(href, translate)
	const messagePath = new MessagePathBuilder(href, isMobile)
	const messagesList = new MessagesListBuilder(href, translate, isMobile, parseInt(LIMIT))
	const tree = new MessagesTreeBuilder()

	if (ctx.state.messageFeatures.hasFeatures()) {
		content.addMessageFeatures(ctx.state.messageFeatures.addNavigation(ctx.state.messageNavigation))
	}

	if (!isMobile) {
		content
			.addMessagesTree(
				tree
					.addMessageID(ctx.state.tree.parentID)
					.addMessagePath(messagePath.addPath(ctx.state.messagePath))
					.addList(messagesList.addTree(ctx.state.tree, ctx.state.parentName, ctx.state.isAuthed))
			)
	} else {
		content.addMessagePath(messagePath.addPath(ctx.state.messagePath))
	}

	layout
		.addTitle(ctx.state.message.title || ctx.state.message.text)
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

	ctx.body = ctx.render("messageEdit", layout.build(), isMobile)
	ctx.status = 200

	ctx.log.info("<-- publicMessageEdit")
}

export default publicMessageEdit
