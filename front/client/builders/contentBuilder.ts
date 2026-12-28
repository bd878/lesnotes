import type { Builder, ScriptsBuilder } from './builder'

export default class ContentBuilder implements ScriptsBuilder {
	scripts: string[] = []
	private messageEditForm?: object
	private messageView?: object
	private newMessageForm?: object
	private nestedMessageView?: object
	private messagePath?: object
	private header?: object
	private messagesTree?: object
	private messageFeatures?: object
	private controlPanel?: object
	private messageHeader?: object

	addMessagesTree(tree: ScriptsBuilder) {
		this.messagesTree = tree.build()
		this.scripts.push(...tree.scripts)
		return this
	}

	addMessageHeader(header: Builder) {
		this.messageHeader = header.build()
		return this
	}

	addMessageFeatures(features: Builder) {
		this.messageFeatures = features.build()
		return this
	}

	addMessageView(view: Builder) {
		this.messageView = view.build()
		return this
	}

	addNewMessageForm(form: Builder) {
		this.newMessageForm = form.build()
		return this
	}

	addMessageEditForm(form: ScriptsBuilder) {
		this.messageEditForm = form.build()
		this.scripts.push(...form.scripts)
		return this
	}

	addNestedMessageView(view: ScriptsBuilder) {
		this.nestedMessageView = view.build()
		this.scripts.push(...view.scripts)
		return this
	}

	addControlPanel(panel: Builder) {
		this.controlPanel = panel.build()
		return this
	}

	addHeader(header: Builder) {
		this.header = header.build()
		return this
	}

	addMessagePath(messagePath: Builder) {
		this.messagePath = messagePath.build()
		return this
	}

	build() {
		return {
			hasFeatures: this.messageFeatures != undefined,
			hasMessage: this.messageView != undefined
						|| this.messageEditForm != undefined
						|| this.newMessageForm != undefined,
			hasMessagesTree: this.messagesTree != undefined,

			messagePath: this.messagePath,
			messageEditForm: this.messageEditForm,
			messageView: this.messageView,
			nestedMessageView: this.nestedMessageView,
			header: this.header,
			messageFeatures: this.messageFeatures,
			newMessageForm: this.newMessageForm,
			messagesTree: this.messagesTree,
			controlPanel: this.controlPanel,
			messageHeader: this.messageHeader,
		}
	}
}
