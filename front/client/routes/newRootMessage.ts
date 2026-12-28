import NewMessageBuilder from '../builders/newMessageBuilder'
import HomeContentBuilder from '../builders/homeContentBuilder'
import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';

async function newRootMessage(ctx) {
	ctx.log.info("--> newMessage")

	const { href, translate } = ctx.state
	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const messageForm = new NewMessageBuilder(href, translate)
	const content = new HomeContentBuilder()
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const header = new HeaderBuilder(href, translate)
	const messagesList = new MessagesListBuilder(href, translate, isMobile, parseInt(LIMIT))
	const auth = new AuthBuilder(href, translate)
	const searchForm = new SearchFormBuilder(href, translate)
	const tree = new MessagesTreeBuilder()

	if (!isMobile) {
		content.addMessagesTree(
			tree.addList(messagesList.addTree(ctx.state.tree, ctx.state.parentName, ctx.state.isAuthed))
		)
	}

	if (ctx.state.tree.count > 0) {
		header.addSearch(searchForm)
	}

	layout
		.addFooter()
		.addContent(
			content
				.addNewMessageForm(
					messageForm.addFilesList([])
				)
				.addControlPanel(
					panel.addAuth(auth.addLogout())
				)
				.addHeader(header.addNewNote(ctx.state.newNoteHref))
		)

	ctx.body = ctx.render("home", layout.build(), isMobile)
	ctx.status = 200;

	ctx.log.info("<-- newMessage")
}

export default newRootMessage
