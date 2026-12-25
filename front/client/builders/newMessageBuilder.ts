import Config from 'config';
import type { FileWithMime } from '../types';
import mustache from 'mustache';
import * as is from '../third_party/is';
import { readFileSync } from 'node:fs';
import { resolve, join } from 'node:path';
import AbstractBuilder from './abstractBuilder';

let filesListTemplate = readFileSync(resolve(join(Config.get('basedir'),'templates/files_list/desktop/files_list.mustache')), { encoding: 'utf-8' });
let filesListTemplateMobile = readFileSync(resolve(join(Config.get('basedir'),'templates/files_list/mobile/files_list.mustache')), { encoding: 'utf-8' });

let newMessageFormTemplate = readFileSync(resolve(join(Config.get('basedir'),'templates/new_message_form/desktop/new_message_form.mustache')), { encoding: 'utf-8' });
let newMessageFormTemplateMobile = readFileSync(resolve(join(Config.get('basedir'),'templates/new_message_form/mobile/new_message_form.mustache')), { encoding: 'utf-8' });

class NewMessageBuilder extends AbstractBuilder {
	filesList = undefined
	messageID = 0
	messageName = ""
	redirectUrl = ""

	addFilesList(files: FileWithMime[]) {
		this.filesList = mustache.render(this.isMobile ? filesListTemplateMobile : filesListTemplate, {
			files: files,
		}, {})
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

	addRedirectUrl(redirectUrl: string) {
		this.redirectUrl = redirectUrl
		return this
	}

	build() {
		return mustache.render(this.isMobile ? newMessageFormTemplateMobile : newMessageFormTemplate, {
			hasFiles:         this.filesList != undefined,
			filesSummary:     this.i18n("filesSummary"),
			titlePlaceholder: this.i18n("titlePlaceholder"),
			textPlaceholder:  this.i18n("textPlaceholder"),
			sendButton:       this.i18n("sendButton"),
			sendAction:       "/message/send" + this.search,
			messageID:       this.messageID,
			messageName:     this.messageName,
			redirectUrl:      this.redirectUrl,
		}, {
			filesList:        this.filesList,
		})
	}
}

export default NewMessageBuilder
