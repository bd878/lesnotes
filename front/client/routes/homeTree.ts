import LayoutBuilder from '../builders/layoutBuilder';
import MessagesTreeBuilder from '../builders/messagesTreeBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import HomeContentBuilder from '../builders/homeContentBuilder'
import HeaderBuilder from '../builders/headerBuilder';
import AuthBuilder from '../builders/authBuilder';
import MessagesListBuilder from '../builders/messagesListBuilder';

async function homeTree(ctx) {
	ctx.log.info("--> homeTree")

	const { href, translate } = ctx.state
	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const content = new HomeContentBuilder()
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const header = new HeaderBuilder(href, translate)
	const auth = new AuthBuilder(href, translate)
	const searchForm = new SearchFormBuilder(href, translate)
	const messagesList = new MessagesListBuilder(href, translate, isMobile, parseInt(LIMIT))
	const tree = new MessagesTreeBuilder()

	layout
		.addFooter()
		.addContent(
			content
				.addMessagesTree(
					tree
						.addList(messagesList.addTree(ctx.state.tree, ctx.state.parentName, ctx.state.isAuthed))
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

	ctx.body = ctx.render("messageTree", layout.build(), isMobile)
	ctx.status = 200;

	ctx.log.info("<-- homeTree")
}

export default homeTree
