import type { Builder, Href, Translate } from './builder'

export default class SearchFormBuilder implements Builder {
	private query = ""
	private messageID = 0
	private messageName = ""

	constructor(private readonly href: Href, private readonly translate: Translate) {}

	addQuery(query: string) {
		this.query = query
		return this
	}

	addMessageID(messageID: number) {
		this.messageID = messageID
		return this
	}

	addMessageName(name: string) {
		this.messageName = name
		return this
	}

	build() {
		return {
			action: this.href("/message/search"),
			query: this.query,
			messageID: this.messageID,
			messageName: this.messageName,
			searchPlaceholder: this.translate("searchPlaceholder"),
		}
	}
}
