import type { SearchMessagesList, SearchMessage } from '../api/models'
import type { Translate } from './builder'
import type { Href } from '../utils/href'
import ContentBuilder from './contentBuilder'

export default class SearchContentBuilder extends ContentBuilder {
	private messagesList?: {
		noMessagesText: string
		messages: (SearchMessage & { messageHref: string, openMessageHref: string })[]
	}

	constructor(
		private readonly href: Href,
		private readonly translate: Translate,
		private readonly isMobile: boolean,
	) {
		super()
	}

	addMessagesList(list: SearchMessagesList) {
		this.messagesList = {
			noMessagesText: this.translate("noMessagesText"),
			messages: list.messages.map(message => ({
				...message,
				messageHref: this.href(`/search/${message.ID}`),
				openMessageHref: this.href(this.isMobile ? `/${message.name}/tree` : `/${message.name}`),
			})),
		}

		return this
	}

	build() {
		return { ...super.build(), messagesList: this.messagesList }
	}
}
