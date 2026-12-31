import type { Message } from '../api/models'
import type { Builder } from './builder'

import crop from '../utils/crop'

export default class MessagePathBuilder implements Builder {
	private path: object[] = []
	private lastMessage?: object

	constructor(private readonly isMobile: boolean) {}

	addPath(path: Message[]) {
		this.path = path.map(message => {
			const href = this.isMobile && message.name ? `/${message.name}/tree` : `/${message.name}`

			return {
				messageTitle: "/" + crop(message.title || message.text, 30),
				href,
			}
		})

		this.lastMessage = this.path.pop()

		return this
	}

	build() {
		return {
			path: this.path,
			lastMessage: this.lastMessage,
			lastMessageTarget: "_self",
			lastMessageExternal: false,
		}
	}
}
