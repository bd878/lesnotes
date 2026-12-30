import type { Message, MessagesList } from '../api/models'
import type { Builder, Href, Translate } from './builder'

interface ListData {
	loadMoreHref?: string
	noMessagesText: string
	messages: object[]
}

export default class MessagesListBuilder implements Builder<ListData> {
	private tree: MessagesList
	private currentMessageID?: number

	constructor(
		private readonly href: Href,
		private readonly translate: Translate,
		private readonly isMobile: boolean,
		private readonly isOwner: boolean,
		private readonly limit: number,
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
		return this.buildList(this.tree, this.tree.parentID ?? 0)
	}

	private buildList(list: MessagesList, messageID: number): ListData {
		return {
			loadMoreHref: this.loadMoreHref(list, messageID),
			noMessagesText: this.translate("noMessagesText"),
			messages: list.messages.map(message => this.buildMessage(message)),
		}
	}

	private buildMessage(message: Message) {
		const { ID, title, text, count, highlight, messages: childList } = message
		const children = childList.messages.length ? this.buildList(childList, ID) : undefined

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
		return this.href(this.tree.name ? `/${this.tree.name}/${name}` : `/messages/${ID}`)
	}

	private openMessageHref({ name, count }: Message) {
		if (!this.isOwner && !count) {
			return
		}

		if (this.isMobile) {
			return this.href(`/${name}/tree`)
		}

		return this.href(this.isOwner ? `/${name}/new` : `/${name}`)
	}

	private toggleHref({ ID, count }: Message, expanded: boolean) {
		if (!count) {
			return
		}

		return this.href(undefined, { [ID]: expanded ? null : `${this.limit},0` })
	}

	private loadMoreHref(list: MessagesList, messageID: number) {
		if (list.isLastPage) {
			return
		}

		return this.href(undefined, { [messageID]: `${list.count + this.limit},${list.offset}` })
	}
}
