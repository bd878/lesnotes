import type { Builder } from './builder'

export default class MessagesTreeBuilder implements Builder {
	private list?: object
	private messagePath?: object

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
			list: this.list,
			messagePath: this.messagePath,
		}
	}
}
