import type { SearchMessagesList } from '../api/models'
import type { Builder, Href, Translate } from './builder'

export default class SearchMessagesListBuilder implements Builder {
	private messagesList?: object

	constructor(
		private readonly href: Href,
		private readonly translate: Translate,
		private readonly isMobile: boolean,
	) {}

	addList(list: SearchMessagesList) {
		this.messagesList = {
			noMessagesText: this.translate("noMessagesText"),
			messages: list.messages.map(message => ({
				ID: message.ID,
				label: message.title || message.text,
				messageHref: this.href(`/search/${message.ID}`),
				openMessageHref: this.href(this.isMobile ? `/${message.name}/tree` : `/${message.name}`),
			})),
		}

		return this
	}

	build() {
		return this.messagesList
	}
}
