import AutosaveMessage from './autosaveMessage';
import onFilesListClick from './onFilesListClick';
import getByID from '../../scripts/getByID'

const elems = {
	form:      document.createElement("form"),
	button:    document.createElement("button"),
	anchor:    document.createElement("a"),
	span:      document.createElement("span"),
	input:     document.createElement("input"),
	textarea:  document.createElement("textarea"),

	get messageEditFormElem():       HTMLFormElement     { return getByID("edit-message-form",     this.form)   as HTMLFormElement },
	get saveButtonElem():            HTMLButtonElement   { return getByID("save-message",          this.button) as HTMLButtonElement },
	get savingElem():                HTMLSpanElement     { return getByID("saving-message",        this.span)   as HTMLSpanElement },
	get cancelEditElem():            HTMLAnchorElement   { return getByID("cancel-edit",           this.anchor) as HTMLAnchorElement },
	get publicMessageLinkElem():     HTMLAnchorElement   { return getByID("public-message-link",   this.anchor) as HTMLAnchorElement },
	get filesListElem():             HTMLDivElement      { return getByID("files-list",            this.button) as HTMLDivElement },
	get filesInputElem():            HTMLInputElement    { return getByID("files-input",           this.input) as HTMLInputElement },
	get fileIDs():                   number[]            { return Array.from(this.filesListElem.querySelectorAll("[data-file-id]"), (file: HTMLElement) => Number(file.dataset.fileId)) },
}

function init() {
	const autosave = new AutosaveMessage(elems, elems.fileIDs)

	elems.messageEditFormElem.addEventListener("input",  autosave.onInput)
	elems.messageEditFormElem.addEventListener("submit", autosave.onSubmit)
	elems.filesListElem.addEventListener("click",        e => onFilesListClick(elems, e))
}

init()
