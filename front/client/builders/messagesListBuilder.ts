import type { Message, MessagesList } from '../api/models'
import type { Builder, Href, Translate } from './builder'

const pageStep = 10

interface ListData {
	loadPreviousHref?: string
	loadNextHref?: string
	previousCount: number
	nextCount: number
	previousText: string
	nextText: string
	noMessagesText: string
	messages: object[]
}

export default class MessagesListBuilder implements Builder<ListData> {
	private tree: MessagesList
	private currentMessageID?: number
	private pages: Record<string, string> = {}

	constructor(
		private readonly href: Href,
		private readonly translate: Translate,
		private readonly isMobile: boolean,
		private readonly isOwner: boolean,
	) {}

	addTree(tree: MessagesList) {
		this.tree = tree

		return this
	}

	addCurrentMessageID(id: number) {
		this.currentMessageID = id

		return this
	}

	build() {
		this.pages = {}
		this.collectPages(this.tree)

		return this.buildList(this.tree)
	}

	// this.pages = {
	//     0:   "100,10,10",
	//     100: "300,10,10",
	//     300: "650,10,10",
	// }
	// this.href("/messages/651", this.pages)
	// => /messages/651?0=100,10,10&100=300,10,10&300=650,10,10
	private collectPages(list: MessagesList) {
		this.pages[list.parentID] = this.window(list)

		for (const message of list.messages) {
			if (message.messages.messages.length) {
				this.collectPages(message.messages)
			}
		}
	}

	private buildList(list: MessagesList): ListData {
		return {
			loadPreviousHref: list.isFirstPage ? undefined : this.pageHref(list, true),
			loadNextHref: list.isLastPage ? undefined : this.pageHref(list, false),
			previousCount: list.offset,
			nextCount: list.total - list.offset - list.count,
			previousText: this.translate("loadPrevious"),
			nextText: this.translate("loadNext"),
			noMessagesText: this.translate("noMessagesText"),
			messages: list.messages.map(message => this.buildMessage(message)),
		}
	}

	private buildMessage(message: Message) {
		const { ID, title, text, count, highlight, messages: childList } = message
		const children = childList.messages.length ? this.buildList(childList) : undefined

		return {
			ID, title, text, count, highlight,
			current: ID === this.currentMessageID,
			draggable: this.isOwner,
			messageHref: this.messageHref(message),
			openMessageHref: this.openMessageHref(message),
			toggleHref: this.toggleHref(message, !!children),
			children,
		}
	}

	private messageHref({ ID, name }: Message) {
		const href = this.href(this.tree.name ? `/${this.tree.name}/${name}` : `/messages/${ID}`, this.pages)

		return this.isMobile ? href : href + "#list-" + ID
	}

	private openMessageHref({ name, count }: Message) {
		if (!this.isOwner && !count) {
			return
		}

		if (this.isMobile) {
			return this.href(`/${name}/tree`, this.pages)
		}

		return this.href(this.isOwner ? `/${name}/new` : `/${name}`, this.pages)
	}

	private toggleHref({ ID, count, highlight }: Message, expanded: boolean) {
		if (!count) {
			return
		}

		const closed = highlight && ID !== this.currentMessageID ? "0,0,0" : null
		return this.href(undefined, { ...this.pages, [ID]: expanded ? closed : `0,0,${pageStep}` }) + "#list-" + ID
	}

	private window(list: MessagesList, moreBefore = 0, moreAfter = 0) {
		const anchor = list.anchor || 0
		const before = anchor ? list.messages.findIndex(message => message.ID === anchor) : 0
		const after = anchor ? list.count - before - 1 : list.count

		return `${anchor},${before + moreBefore},${after + moreAfter}`
	}

	private pageHref(list: MessagesList, previous: boolean) {
		const id = list.parentID
		const page = previous ? this.window(list, pageStep) : this.window(list, 0, pageStep)
		const href = this.href(undefined, { ...this.pages, [id]: page })
		const edge = previous ? list.messages[0] : list.messages.at(-1)

		return edge ? href + "#list-" + edge.ID : href
	}
}
