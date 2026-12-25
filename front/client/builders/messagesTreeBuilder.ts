import type {Message} from '../api/models';
import type {Builder} from './builder';
import Config from 'config';
import mustache from 'mustache';
import { readFileSync } from 'node:fs';
import { resolve, join } from 'node:path';
import AbstractPublicBuilder from './abstractPublicBuilder';

let messagesTreeTemplate = readFileSync(resolve(join(Config.get('basedir'),'templates/messages_tree/desktop/messages_tree.mustache')), { encoding: 'utf-8' });
let messagesTreeTemplateMobile = readFileSync(resolve(join(Config.get('basedir'),'templates/messages_tree/mobile/messages_tree.mustache')), { encoding: 'utf-8' });

class MessagesTreeBuilder extends AbstractPublicBuilder {
	messageID = 0
	list = undefined
	messagePath = undefined

	scripts = [`/${Config.get("public_path")}/components/messagesTree/messagesTreeScript.js`]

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
		return mustache.render(this.isMobile ? messagesTreeTemplateMobile : messagesTreeTemplate, {
			messageID: this.messageID,
		}, {
			list:       this.list,
			messagePath: this.messagePath,
		})
	}
}

export default MessagesTreeBuilder
