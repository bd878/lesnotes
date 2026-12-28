import type { Builder } from './builder'

export default class MessageHeaderBuilder implements Builder {
	private messagePath?: object

	addMessagePath(path: string) {
		this.messagePath = {
			path,
		}
		return this
	}

	build() {
		return {
			messagePath: this.messagePath,
		}
	}
}
