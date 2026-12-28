import LayoutBuilder from '../builders/layoutBuilder';
import AuthBuilder from '../builders/authBuilder';
import HeaderBuilder from '../builders/headerBuilder';
import SearchContentBuilder from '../builders/searchContentBuilder';
import SearchFormBuilder from '../builders/searchFormBuilder';
import ControlPanelBuilder from '../builders/controlPanelBuilder';

async function searchResult(ctx) {
	ctx.log.info("--> searchResult")

	const { href, translate } = ctx.state
	const { isMobile } = ctx.userAgent

	const panel = new ControlPanelBuilder()
	const layout = new LayoutBuilder(href, translate, ctx.assets)
		.addPreferences(ctx.state.lang, ctx.state.theme, ctx.state.fontSize)
	const auth = new AuthBuilder(href, translate)
	const header = new HeaderBuilder(href, translate)
	const content = new SearchContentBuilder(href, translate, isMobile)
	const searchForm = new SearchFormBuilder(href, translate)
		.addQuery(ctx.state.search.query)

	layout
		.addTitle(ctx.state.search.query)
		.addFooter()
		.addContent(
			content
				.addHeader(
					ctx.state.isAuthed
						? header.addSearch(searchForm).addNewNote(ctx.state.newNoteHref)
						: header.addSearch(searchForm)
				)
				.addControlPanel(panel.addAuth(ctx.state.isAuthed ? auth.addLogout() : auth.addLogin()))
				.addMessagesList(ctx.state.list)
		)

	ctx.body = ctx.render("search", layout.build(), isMobile)
	ctx.status = 200;

	ctx.log.info("<-- searchResult")
}

export default searchResult
