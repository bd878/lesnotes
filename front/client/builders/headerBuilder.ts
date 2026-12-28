import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'

export default class HeaderBuilder implements Builder {
	private searchForm?: object
	private newNote?: { newNoteButton: string, newNoteHref: string }
	private auth?: object

	constructor(private readonly href: Href, private readonly translate: Translate) {}

	addSearch(search: Builder) {
		this.searchForm = search.build()
		return this
	}

	addNewNote(href?: string) {
		this.newNote = {
			newNoteButton: this.translate("newNote"),
			newNoteHref: href || this.href("/home"),
		}
		return this
	}

	addAuth(auth: Builder) {
		this.auth = auth.build()
		return this
	}

	build() {
		return {
			mainHref: "/",

			searchForm: this.searchForm,
			newNote: this.newNote,
			auth: this.auth,
		}
	}
}
