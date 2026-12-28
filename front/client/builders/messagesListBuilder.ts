import type { MessagesList } from '../api/models'
import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'

interface ListData {
	messageID: number
	hasPagination: boolean
	isLastPage: boolean
	loadMoreHref: string
	noMessagesText: string
	messages: {
		ID: number
		title: string
		text: string
		count: number
		highlight: boolean
		draggable: boolean
		showMessageLink: boolean
		messageHref: string
		openMessageHref: string
		foldHref?: string
		unfoldHref?: string
		messages?: ListData
	}[]
}

export default class MessagesListBuilder implements Builder<ListData> {
	private tree: MessagesList
	private parentName = ""
	private isAuthed = false

	constructor(
		private readonly href: Href,
		private readonly translate: Translate,
		private readonly isMobile: boolean,
		private readonly limit: number,
	) {}

	addTree(tree: MessagesList, parentName = "", isAuthed = false) {
		this.tree = tree
		this.parentName = parentName
		this.isAuthed = isAuthed
		return this
	}

	build() {
		return this.buildList(this.tree, this.tree.parentID ?? 0)
	}

	private buildList(list: MessagesList, messageID: number): ListData {
		const limit = this.limit

		return {
			messageID,
			isLastPage: list.isLastPage,
			hasPagination: !(list.isFirstPage && list.isLastPage),
			loadMoreHref: this.href(undefined, { [messageID]: `${list.count + limit},${list.offset}` }),
			noMessagesText: this.translate("noMessagesText"),
			messages: list.messages.map(message => {
				const { ID, title, text, count, highlight, name } = message
				const openPath = this.isMobile ? `/${name}/tree` : this.isAuthed ? `/${name}/new` : `/${name}`

				return {
					ID, title, text, count, highlight,
					draggable: this.isAuthed,
					showMessageLink: this.isAuthed || count > 0,
					messageHref: this.href(this.parentName ? `/${this.parentName}/${name}` : `/messages/${ID}`),
					openMessageHref: this.href(openPath),
					foldHref: count ? this.href(undefined, { [ID]: null }) : undefined,
					unfoldHref: count ? this.href(undefined, { [ID]: `${limit},0` }) : undefined,
					messages: message.messages.messages.length ? this.buildList(message.messages, ID) : undefined,
				}
			}),
		}
	}
}
