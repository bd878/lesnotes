import NewMessageBuilder from '../builders/newMessageBuilder'
import MessageContentBuilder from '../builders/messageContentBuilder'
import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import MessagePathBuilder from '../builders/messagePathBuilder'
import MessagesListBuilder from '../builders/messagesListBuilder';

async function newMessage(ctx) {
	ctx.log.info("--> newMessage")

	const { href, translate } = ctx.state
	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const messageForm = new NewMessageBuilder(href, translate)
	const content = new MessageContentBuilder()
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const header = new HeaderBuilder(href, translate)
	const auth = new AuthBuilder(href, translate)
	const searchForm = new SearchFormBuilder(href, translate)
	const messagesList = new MessagesListBuilder(href, translate, isMobile, parseInt(LIMIT))
	const messagePath = new MessagePathBuilder(href, isMobile)
	const tree = new MessagesTreeBuilder()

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

		messageForm.addRedirectUrl((ctx.state.parentName ? `/${ctx.state.parentName}/tree` : "/") + ctx.search)
	}

	layout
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

	ctx.body = ctx.render("home", layout.build(), isMobile)
	ctx.status = 200

	ctx.log.info("<-- newMessage")
}

export default newMessage
