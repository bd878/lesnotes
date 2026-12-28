import type { Builder } from './builder'

export default class MessagesTreeBuilder implements Builder {
	private messageID = 0
	private list?: object
	private messagePath?: object

	scripts = ["/components/messagesTree/messagesTreeScript.js"]

	addMessageID(id: number) {
		this.messageID = id
		return this
	}

	addList(list: Builder) {
		this.list = list.build()
		return this
	}

	addMessagePath(messagePath: Builder) {
		this.messagePath = messagePath.build()
		return this
	}

	build() {
		return {
			messageID: this.messageID,

			list: this.list,
			messagePath: this.messagePath,
		}
	}
}
